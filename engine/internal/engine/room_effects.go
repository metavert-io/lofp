package engine

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/metavert-io/lofp/internal/gameworld"
)

type RoomEffect struct {
	SpellID   int
	Caster    string
	ExpiresAt time.Time
}

func (e *GameEngine) addRoomEffect(roomNum int, effect RoomEffect) {
	e.roomEffectMu.Lock()
	defer e.roomEffectMu.Unlock()

	effects := e.roomEffects[roomNum]

	for i := range effects {
		if effects[i].SpellID == effect.SpellID {
			effects[i] = effect
			e.roomEffects[roomNum] = effects
			return
		}
	}

	e.roomEffects[roomNum] = append(effects, effect)
}

func (e *GameEngine) getRoomEffect(roomNum int, spellID int) (RoomEffect, bool) {
	e.roomEffectMu.RLock()
	defer e.roomEffectMu.RUnlock()

	now := time.Now()

	for _, effect := range e.roomEffects[roomNum] {
		if effect.SpellID == spellID && now.Before(effect.ExpiresAt) {
			return effect, true
		}
	}

	return RoomEffect{}, false
}

func (e *GameEngine) dispelRoomEffects(roomNum int) {
	e.roomEffectMu.Lock()

	now := time.Now()

	for i := range e.roomEffects[roomNum] {
		e.roomEffects[roomNum][i].ExpiresAt = now
	}

	e.roomEffectMu.Unlock()

	e.expireRoomEffects()
}

func (e *GameEngine) roomEffectLookLines(roomNum int) []string {
	e.roomEffectMu.RLock()
	defer e.roomEffectMu.RUnlock()

	var lines []string
	now := time.Now()

	for _, effect := range e.roomEffects[roomNum] {
		if !now.Before(effect.ExpiresAt) {
			continue
		}

		switch effect.SpellID {
		case 516:
			lines = append(lines, "A dense wall of thorns rises from the ground.")
		}
	}

	return lines
}

func monsterThornsCrossChance(def *gameworld.MonsterDef) int {
	return max(30, min(90, 25+(def.Body+def.ExtraBody)/2))
}

func (e *GameEngine) monsterCrossThorns(inst *MonsterInstance, def *gameworld.MonsterDef, wall RoomEffect) (bool, []string) {

	name := capArticle(articleFor(
		FormatMonsterName(def, e.monAdjs),
		def.Unique,
	)) + FormatMonsterName(def, e.monAdjs)

	// Is the monster willing to risk injury?
	if !monsterWillCrossThorns(inst, def) {
		return false, []string{
			fmt.Sprintf("%s hesitates before the wall of thorns.", name),
		}
	}

	spell := FindSpellByID(516)
	if spell == nil {
		return false, nil
	}

	// Find the caster for damage credit.
	var caster *Player

	if e.sessions != nil {
		for _, p := range e.sessions.OnlinePlayers() {
			if strings.EqualFold(p.FirstName, wall.Caster) {
				caster = p
				break
			}
		}
	}

	// Physical damage from the thorns.
	dmg := rand.Intn(spell.DmgMax-spell.DmgMin+1) + spell.DmgMin

	if level, ok := def.Immunities[gameworld.ImmunityEdged]; ok {
		dmg = applyImmunity(dmg, level)
	}

	var msgs []string

	msgs = append(msgs, fmt.Sprintf(
		"%s attempts to force its way through the wall of thorns! [%d Damage]",
		name, dmg,
	))

	if dmg > 0 {
		result := e.damageMonster(caster, inst.ID, dmg, false, false)

		if result.Killed {
			msgs = append(msgs, fmt.Sprintf(
				"%s collapses, dead!", name,
			))

			e.handleMonsterDeath(caster, inst, def)

			return false, msgs
		}
	}

	// Can the monster physically penetrate the wall?
	if rand.Intn(100) >= monsterThornsCrossChance(def) {
		msgs = append(msgs, fmt.Sprintf(
			"%s recoils from the wall of thorns.", name,
		))

		return false, msgs
	}

	msgs = append(msgs, fmt.Sprintf(
		"%s forces its way through the wall of thorns!", name,
	))

	remaining := time.Until(wall.ExpiresAt)

	if remaining > 0 {
		inst.ApplyStatEffect(
			516,
			EffectSourceSpell,
			RepelPlantsEffect,
			1,
			remaining,
			0,
		)
	}

	return true, msgs
}

func (e *GameEngine) expireRoomEffects() {
	e.roomEffectMu.Lock()

	now := time.Now()
	roomMsgs := make(map[int][]string)

	for roomNum, effects := range e.roomEffects {
		active := effects[:0]

		for _, effect := range effects {
			if now.Before(effect.ExpiresAt) {
				active = append(active, effect)
				continue
			}

			switch effect.SpellID {
			case 516: // Wall of Thorns
				roomMsgs[roomNum] = append(
					roomMsgs[roomNum],
					"The wall of thorns withers and crumbles into the earth.",
				)
			}
		}

		if len(active) == 0 {
			delete(e.roomEffects, roomNum)
		} else {
			e.roomEffects[roomNum] = active
		}
	}

	e.roomEffectMu.Unlock()

	// Broadcast expiration messages outside the lock.
	if e.roomBroadcast != nil {
		for roomNum, msgs := range roomMsgs {
			e.roomBroadcast(roomNum, "", msgs)
		}
	}
}

func monsterWillCrossThorns(inst *MonsterInstance, def *gameworld.MonsterDef) bool {
	if monsterShouldFlee(inst, def) {
		return false
	}

	chance := 0

	switch {
	case def.Strategy >= 501:
		chance = 100

	case def.Strategy >= 301 && def.Strategy < 500:
		chance = 75

	case def.Strategy >= 201 && def.Strategy < 300:
		chance = 40

	case def.Strategy >= 1 && def.Strategy < 200:
		chance = 15
	}

	return rand.Intn(100) < chance
}

func (e *GameEngine) StartRoomEffectLoop() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			e.expireRoomEffects()
		}
	}()
}
