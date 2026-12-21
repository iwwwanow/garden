#pragma once

#include "game/commands.h"
#include "game/world.h"

#ifdef SPHERE_DEBUG
void DebugLogCommand(const GameCommand& command);
void DebugLogWorld(const WorldState& world);
#else
inline void DebugLogCommand(const GameCommand&) {}
inline void DebugLogWorld(const WorldState&) {}
#endif
