// main.go
package main

import (
	"fmt"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	ArenaWidth      = 2000
	ArenaHeight     = 1000
	ScreenWidth     = 1200
	ScreenHeight    = 800
	Gravity         = 600.0
	JumpSpeed       = -450.0
	PlayerSpeed     = 300.0
	EnemySpeed      = 100.0
	Acceleration    = 10.0  // Acceleration factor
	EnemyKnockback  = 500.0 // Force applied when enemy punches player
	GrenadeCooldown = 2.0   // Seconds between grenade throws
	GrenadeTimer    = 1.5   // Time until grenade explodes
	GrenadeMaxForce = 800.0 // Maximum launch force from grenade
	GrenadeRadius   = 200.0 // Effective radius of grenade explosion
	EnemyCount      = 6
	MaxLives        = 3   // Maximum number of lives
	RespawnDelay    = 2.0 // Seconds to wait before respawn
)

type Player struct {
	Position    rl.Vector2
	Velocity    rl.Vector2
	Width       float32
	Height      float32
	OnGround    bool
	JumpCount   int
	LastGrenade float64 // Timestamp of last grenade throw
	Lives       int     // Player lives
	IsDead      bool    // Death state
	RespawnTime float64 // Time when player can respawn
}

type Enemy struct {
	Position         rl.Vector2
	Velocity         rl.Vector2
	Width            float32
	Height           float32
	OnGround         bool
	Target           *Player // Reference to player for AI
	MaxSpeed         float32
	AirJumpAvailable bool
	Active           bool
	RespawnTimer     float64
}

type Platform struct {
	Rect rl.Rectangle
}

type Collectible struct {
	Rect      rl.Rectangle
	Collected bool
}

type Grenade struct {
	Position rl.Vector2
	Velocity rl.Vector2
	Timer    float32
	Active   bool
	Exploded bool
}

func main() {
	// Initialize window
	rl.InitWindow(ScreenWidth, ScreenHeight, "2D Platformer - Endless Mode")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	// Create player
	player := Player{
		Position:    rl.NewVector2(100, 300),
		Velocity:    rl.NewVector2(0, 0),
		Width:       40,
		Height:      40,
		OnGround:    false,
		JumpCount:   0,
		LastGrenade: 0,
		Lives:       MaxLives,
		IsDead:      false,
		RespawnTime: 0,
	}

	// Create platforms
	platforms := []Platform{
		{Rect: rl.NewRectangle(-600, 750, 1200, 50)}, // Ground
		{Rect: rl.NewRectangle(-400, 600, 150, 20)},
		{Rect: rl.NewRectangle(-200, 500, 150, 20)},
		{Rect: rl.NewRectangle(0, 400, 150, 20)},
		{Rect: rl.NewRectangle(200, 300, 150, 20)},
		{Rect: rl.NewRectangle(400, 200, 150, 20)},
		{Rect: rl.NewRectangle(-700, 550, 150, 20)},
		{Rect: rl.NewRectangle(600, 300, 150, 20)},
		{Rect: rl.NewRectangle(800, 800, 150, 20)},
	}

	// Create enemies (spawn one per platform except ground)
	enemies := make([]Enemy, EnemyCount)
	for i := 0; i < EnemyCount; i++ {
		plat := platforms[i]
		enemies[i] = Enemy{
			Position:         rl.NewVector2(plat.Rect.X+plat.Rect.Width/2-20, 700),
			Velocity:         rl.NewVector2(0, 0),
			Width:            40,
			Height:           40,
			OnGround:         false,
			Target:           &player,
			MaxSpeed:         EnemySpeed + rand.Float32()*50,
			AirJumpAvailable: true,
			Active:           true,
			RespawnTimer:     0,
		}
	}

	// Create collectibles
	collectibles := make([]Collectible, 6)
	spawnCollectibles(collectibles, platforms)

	// Create grenade
	grenade := Grenade{
		Position: rl.NewVector2(0, 0),
		Velocity: rl.NewVector2(0, 0),
		Timer:    0,
		Active:   false,
		Exploded: false,
	}

	camera := rl.NewCamera2D(
		rl.NewVector2(float32(ScreenWidth)/2, float32(ScreenHeight)/2),
		rl.NewVector2(player.Position.X+player.Width/2, player.Position.Y+player.Height/2),
		0,
		1,
	)

	// Game variables
	collectedCount := 0
	gameOver := false
	totalScore := 0

	// Game loop
	for !rl.WindowShouldClose() {
		if !gameOver {
			// Update
			dt := rl.GetFrameTime()
			currentTime := rl.GetTime()

			// Handle player death and respawn
			if player.IsDead {
				if currentTime >= player.RespawnTime {
					// Respawn player
					respawnPlayer(&player)
				}
			} else {
				// Normal player update only if alive
				// Player movement
				if rl.IsKeyDown(rl.KeyD) {
					if player.Velocity.X < PlayerSpeed {
						player.Velocity.X += Acceleration
					}
				} else if rl.IsKeyDown(rl.KeyA) {
					if player.Velocity.X > -PlayerSpeed {
						player.Velocity.X -= Acceleration
					}
				} else {
					player.Velocity.X *= 0.95
					if abs(player.Velocity.X) < 0.01 {
						player.Velocity.X = 0
					}
				}

				// Jump
				if rl.IsKeyPressed(rl.KeyW) && (player.OnGround || player.JumpCount < 2) {
					player.Velocity.Y = JumpSpeed
					if !player.OnGround {
						player.JumpCount++
					}
					player.OnGround = false
				}

				// Throw grenade (Space key, with cooldown)
				if rl.IsKeyPressed(rl.KeySpace) && currentTime-player.LastGrenade >= GrenadeCooldown && !grenade.Active {
					mousePos := rl.GetMousePosition()
					worldMousePos := rl.GetScreenToWorld2D(mousePos, camera)

					direction := rl.Vector2Subtract(worldMousePos,
						rl.NewVector2(player.Position.X+player.Width/2, player.Position.Y+player.Height/2))
					direction = rl.Vector2Normalize(direction)

					grenade.Position = rl.NewVector2(player.Position.X+player.Width/2, player.Position.Y+player.Height/2)
					grenade.Velocity = rl.Vector2Scale(direction, 400)
					grenade.Active = true
					grenade.Exploded = false
					player.LastGrenade = currentTime
				}

				// Apply gravity to player
				player.Velocity.Y += Gravity * dt

				// Update player position and handle collisions
				updatePlayer(&player, platforms, dt, &gameOver, currentTime)
			}

			// Update enemies (always active)
			for i := range enemies {
				if !enemies[i].Active {
					enemies[i].Velocity.X = 0
					enemies[i].Velocity.Y = 0
					// If enemy is defeated, start respawn timer
					if enemies[i].RespawnTimer <= 0 {
						enemies[i].RespawnTimer = rl.GetTime() + 10.0 // Respawn after 15 seconds
					} else if rl.GetTime() >= enemies[i].RespawnTimer {
						// Respawn the enemy
						enemies[i].Active = true
						enemies[i].RespawnTimer = 0
						// Reset enemy position
						enemies[i].Position = rl.NewVector2((rand.Float32()-0.5)*ArenaWidth, (rand.Float32()+0.5)*ScreenHeight/2)
					}
				} else if enemies[i].Position.Y > float32(ScreenHeight+300) {
					enemies[i].Active = false
				} else {
					updateEnemy(&enemies[i], platforms, dt)
					// Check collision with player only if player is alive
					if !player.IsDead && checkCollision(enemies[i].getRect(), player.getRect()) {
						// Enemy "punches" player - apply knockback
						direction := 1.0
						if player.Position.X < enemies[i].Position.X {
							direction = -1.0
						}
						player.Velocity.X = float32(direction * EnemyKnockback)
						player.Velocity.Y = JumpSpeed / 2 // Slight upward knock
						player.OnGround = false
					}
				}
			}

			// Update grenade
			if grenade.Active {

				if !grenade.Exploded {
					// Update grenade position
					grenade.Position.X += grenade.Velocity.X * dt
					grenade.Position.Y += grenade.Velocity.Y * dt
					grenade.Velocity.Y += Gravity * dt

					// Check for collision with platforms
					grenadeRect := rl.NewRectangle(grenade.Position.X, grenade.Position.Y, 10, 10)

					for _, platform := range platforms {
						if rl.CheckCollisionRecs(grenadeRect, platform.Rect) {
							// Explode!
							grenade.Exploded = true
							grenade.Timer = 0.5

							applyGrenadeForce(&grenade, &player, enemies)
						}
					}

					if grenade.Position.Y > ScreenHeight+100 {
						grenade.Active = false
					}

				} else {
					// Update explosion timer
					grenade.Timer -= dt
					if grenade.Timer <= 0 {
						grenade.Active = false
					}
				}
			}

			// Check for collectible collisions (only if player is alive)
			if !player.IsDead {
				for i := range collectibles {
					if !collectibles[i].Collected {
						if rl.CheckCollisionRecs(
							player.getRect(),
							collectibles[i].Rect) {
							collectibles[i].Collected = true
							collectedCount++
							totalScore++
							// In endless mode, respawn collectibles when all are collected
							if collectedCount == 6 {
								collectedCount = 0
								spawnCollectibles(collectibles, platforms)
							}
						}
					}
				}
			}

			// Update camera (follow player even when dead for visual continuity)
			if !player.IsDead {
				camera.Target = rl.NewVector2(player.Position.X+player.Width/2, player.Position.Y+player.Height/2)
			}
		}

		// Draw
		rl.BeginDrawing()
		rl.ClearBackground(rl.SkyBlue)

		rl.BeginMode2D(camera)

		// Draw platforms
		for _, platform := range platforms {
			rl.DrawRectangleRec(platform.Rect, rl.DarkGray)
		}

		// Draw collectibles
		for _, collectible := range collectibles {
			if !collectible.Collected {
				rl.DrawRectangleRec(collectible.Rect, rl.Gold)
			}
		}

		// Draw enemies
		for _, enemy := range enemies {
			if enemy.Active {
				rl.DrawRectangle(int32(enemy.Position.X), int32(enemy.Position.Y), int32(enemy.Width), int32(enemy.Height), rl.DarkPurple)
			}
		}

		// Draw grenade
		if grenade.Active {
			if !grenade.Exploded {
				rl.DrawCircle(int32(grenade.Position.X), int32(grenade.Position.Y),
					10, rl.Orange)
			} else {
				// Draw explosion
				rl.DrawCircle(int32(grenade.Position.X), int32(grenade.Position.Y),
					GrenadeRadius*(1-grenade.Timer/0.5), rl.Orange)
			}
		}

		// Draw player
		if !player.IsDead {
			rl.DrawRectangle(int32(player.Position.X), int32(player.Position.Y), int32(player.Width), int32(player.Height), rl.Red)
		}

		rl.EndMode2D()

		// Draw UI
		rl.DrawText("Use A/D to move, W to jump, Space to throw grenade", 10, 10, 20, rl.Black)
		rl.DrawText(fmt.Sprintf("Collectibles: %d/6", collectedCount), 10, 40, 20, rl.Black)
		rl.DrawText(fmt.Sprintf("Lives: %d", player.Lives), 10, 70, 20, rl.Black)
		rl.DrawText(fmt.Sprintf("Score: %d", totalScore), 10, 100, 20, rl.Black)

		// Show respawn countdown
		if player.IsDead && !gameOver {
			timeLeft := player.RespawnTime - rl.GetTime()
			if timeLeft > 0 {
				rl.DrawText(fmt.Sprintf("Respawning in %.1f...", timeLeft), ScreenWidth/2-100, ScreenHeight/2, 30, rl.Orange)
			}
		}

		if gameOver {
			rl.DrawText("Game Over! All lives lost!", ScreenWidth/2-250, ScreenHeight/2-50, 40, rl.Red)
			rl.DrawText(fmt.Sprintf("Final Score: %d", totalScore), ScreenWidth/2-150, ScreenHeight/2, 40, rl.Black)
			rl.DrawText("Press R to restart", ScreenWidth/2-100, ScreenHeight/2+50, 20, rl.White)

			// Restart functionality
			if rl.IsKeyPressed(rl.KeyR) {
				// Reset game state
				player = Player{
					Position:    rl.NewVector2(100, 300),
					Velocity:    rl.NewVector2(0, 0),
					Width:       40,
					Height:      40,
					OnGround:    false,
					JumpCount:   0,
					LastGrenade: 0,
					Lives:       MaxLives,
					IsDead:      false,
					RespawnTime: 0,
				}
				collectedCount = 0
				gameOver = false
				spawnCollectibles(collectibles, platforms)
				grenade.Active = false
			}
		}

		rl.EndDrawing()
	}
}

// Helper methods for rectangles
func (p *Player) getRect() rl.Rectangle {
	return rl.NewRectangle(p.Position.X, p.Position.Y, p.Width, p.Height)
}

func (e *Enemy) getRect() rl.Rectangle {
	return rl.NewRectangle(e.Position.X, e.Position.Y, e.Width, e.Height)
}

func checkCollision(r1, r2 rl.Rectangle) bool {
	return rl.CheckCollisionRecs(r1, r2)
}

func updatePlayer(player *Player, platforms []Platform, dt float32, gameOver *bool, currentTime float64) {
	// Store previous position for collision resolution
	prevX := player.Position.X
	prevY := player.Position.Y

	// Update position
	player.Position.X += player.Velocity.X * dt
	player.Position.Y += player.Velocity.Y * dt

	// Check if player fell off the screen
	if player.Position.Y > float32(ScreenHeight+100) {
		killPlayer(player, currentTime, gameOver)
		return
	}

	// Create player rectangle
	playerRect := player.getRect()

	// Reset ground status
	player.OnGround = false

	// Check collisions with each platform
	for _, platform := range platforms {
		if rl.CheckCollisionRecs(playerRect, platform.Rect) {
			// Calculate collision sides
			dx := (prevX + player.Width/2) - (platform.Rect.X + platform.Rect.Width/2)
			dy := (prevY + player.Height/2) - (platform.Rect.Y + platform.Rect.Height/2)

			slope := abs(player.Height/2+platform.Rect.Height/2) / abs(player.Width/2+platform.Rect.Width/2)

			// Use absolute values to determine collision direction
			if slope > abs(dy/dx) {
				// Horizontal collision
				if dx > 0 {
					// Colliding from right
					player.Position.X = platform.Rect.X + platform.Rect.Width
					player.Velocity.X = 0
				} else {
					// Colliding from left
					player.Position.X = platform.Rect.X - player.Width
					player.Velocity.X = 0
				}
			} else {
				// Vertical collision
				if player.Velocity.Y > 0 { // Falling
					player.Position.Y = platform.Rect.Y - player.Height
					player.Velocity.Y = 0
					player.OnGround = true
					player.JumpCount = 0
				} else if player.Velocity.Y < 0 { // Hitting from below
					player.Position.Y = platform.Rect.Y + platform.Rect.Height
					player.Velocity.Y = 0
				}
			}
		}
	}

}

func killPlayer(player *Player, currentTime float64, gameOver *bool) {
	player.Lives--
	if player.Lives <= 0 {
		*gameOver = true
	} else {
		player.IsDead = true
		player.RespawnTime = currentTime + RespawnDelay
	}
}

func respawnPlayer(player *Player) {
	// Reset player to spawn position
	player.Position = rl.NewVector2(100, 300)
	player.Velocity = rl.NewVector2(0, 0)
	player.OnGround = false
	player.JumpCount = 0
	player.IsDead = false
}

func updateEnemy(enemy *Enemy, platforms []Platform, dt float32) {
	if isOverVoid(*enemy, platforms) {
		// half the time when a double jump is available jump regardless of if there is already a
		// good platform ot land on to allow for more options
		if enemy.AirJumpAvailable && rand.Float64() > 0.5 {
			enemy.Velocity.Y = JumpSpeed
			enemy.OnGround = false
			enemy.AirJumpAvailable = false
		}
		goodPlatform := selectReachablePlatform(*enemy, platforms)
		if goodPlatform != nil {
			moveTowardsPlatform(enemy, *goodPlatform)
		}
	} else if enemy.Target != nil {
		dir := float32(0)

		if enemy.Target.Position.X > enemy.Position.X+enemy.MaxSpeed*dt {
			dir = 1
		} else if enemy.Target.Position.X < enemy.Position.X-enemy.MaxSpeed*dt {
			dir = -1
		} else {
			enemy.Velocity.X *= 0.95
			if abs(enemy.Velocity.X) < 0.01 {
				enemy.Velocity.X = 0
			}
		}

		// check if enemy will be overvoid at start of next tick
		checkPos := enemy
		checkPos.Position.X += dir * Acceleration * dt
		if !isOverVoid(*checkPos, platforms) {
			// only follow default pursuit logic if not risking self preservation
			if (dir > 0 && enemy.Velocity.X < enemy.MaxSpeed) || (dir < 0 && enemy.Velocity.X > -enemy.MaxSpeed) {
				enemy.Velocity.X += dir * Acceleration

			}
		}

		// Occasional jump if on ground and player is above
		if enemy.OnGround && enemy.Target.Position.Y < enemy.Position.Y-50 && rand.Float32() < 0.04 {
			enemy.Velocity.Y = JumpSpeed
			enemy.OnGround = false
		}
	}

	// Apply gravity
	enemy.Velocity.Y += Gravity * dt

	// Update position (similar to player)
	prevX := enemy.Position.X
	prevY := enemy.Position.Y
	enemy.Position.X += enemy.Velocity.X * dt
	enemy.Position.Y += enemy.Velocity.Y * dt

	// Handle platform collisions (similar to player)
	enemyRect := enemy.getRect()
	enemy.OnGround = false
	for _, platform := range platforms {
		if rl.CheckCollisionRecs(enemyRect, platform.Rect) {
			dx := (prevX + enemy.Width/2) - (platform.Rect.X + platform.Rect.Width/2)
			dy := (prevY + enemy.Height/2) - (platform.Rect.Y + platform.Rect.Height/2)
			slope := abs(enemy.Height/2+platform.Rect.Height/2) / abs(enemy.Width/2+platform.Rect.Width/2)

			if slope > abs(dy/dx) {
				// Horizontal collision
				if dx > 0 {
					enemy.Position.X = platform.Rect.X + platform.Rect.Width
					enemy.Velocity.X = 0
				} else {
					enemy.Position.X = platform.Rect.X - enemy.Width
					enemy.Velocity.X = 0
				}
			} else {
				// Vertical collision
				if enemy.Velocity.Y > 0 {
					enemy.Position.Y = platform.Rect.Y - enemy.Height
					enemy.Velocity.Y = 0
					enemy.OnGround = true
					enemy.AirJumpAvailable = true
				} else if enemy.Velocity.Y < 0 {
					enemy.Position.Y = platform.Rect.Y + platform.Rect.Height
					enemy.Velocity.Y = 0
				}
			}
		}
	}

}

func isOverVoid(enemy Enemy, platforms []Platform) bool {
	for _, platform := range platforms {
		if enemy.OnGround || (enemy.Position.Y <= platform.Rect.Y &&
			enemy.Position.X >= platform.Rect.X && enemy.Position.X <= platform.Rect.X+platform.Rect.Width) {
			return false
		}
	}
	return true
}

func selectReachablePlatform(enemy Enemy, platforms []Platform) *Platform {
	var randomPlatform *Platform
	validPlatforms := make([]*Platform, 0)
	for _, platform := range platforms {
		if platform.Rect.Y > enemy.Position.Y {
			// Calculate if the platform is reachable
			if isPlatformReachable(enemy, platform) {
				validPlatforms = append(validPlatforms, &platform)
			}
		}
	}
	if len(validPlatforms) > 0 {
		randomIndex := rand.Intn(len(validPlatforms))
		randomPlatform = validPlatforms[randomIndex]
	}

	return randomPlatform
}

func isPlatformReachable(enemy Enemy, platform Platform) bool {
	// Implement physics calculations to determine if the platform is reachable
	dist := abs(enemy.Position.Y - (platform.Rect.Y - enemy.Height))

	distHorizontal := math.Min(
		float64(abs(enemy.Position.X-(platform.Rect.X+platform.Rect.Width))),
		float64(abs(platform.Rect.X-(enemy.Position.X+enemy.Width))),
	)
	// println(distHorizontal, maxHorizontalDistance(enemy, float64(dist)))
	if distHorizontal < maxHorizontalDistance(enemy, float64(dist)) {

		return true
	}
	return false
}

func maxHorizontalDistance(enemy Enemy, verticalDistance float64) float64 {
	// Calculate the time it takes to fall the given vertical distance
	// Using the kinematic equation: y = 0.5 * g * t^2
	// Solving for t: t = sqrt((2 * y) / g)
	v0 := float64(enemy.Velocity.Y)
	time := (-v0 + math.Sqrt(v0*v0+(2*Gravity*verticalDistance))) / Gravity

	// Calculate the maximum horizontal speed the bot can achieve in this time
	// Using the kinematic equation: v = u + a * t
	// Assuming initial horizontal speed u = 0
	accel := Acceleration / float64(rl.GetFrameTime())
	maxPossibleSpeed := accel * time

	maxSpeed := float64(enemy.MaxSpeed)

	// The bot's speed cannot exceed MaxSpeed
	if maxPossibleSpeed > maxSpeed {
		maxPossibleSpeed = maxSpeed
	}
	// Calculate the horizontal distance covered
	// Using the kinematic equation: x = u * t + 0.5 * a * t^2

	vx0 := float64(abs(enemy.Velocity.X)) // simplifying to give a more generous result
	horizontalDistance := vx0*time + 0.5*accel*math.Pow(time, 2)

	// If the bot reaches max speed before the time is up, calculate the distance accordingly
	if maxPossibleSpeed == maxSpeed {
		// Time to reach max speed: t_max_speed = MaxSpeed / a
		timeToMaxSpeed := (maxSpeed - vx0) / accel

		// Distance covered while accelerating to max speed: x1 = 0.5 * a * t_max_speed^2
		distanceAccelerating := vx0*timeToMaxSpeed + 0.5*accel*math.Pow(timeToMaxSpeed, 2)

		// Distance covered while moving at max speed: x2 = MaxSpeed * (t - t_max_speed)
		distanceAtMaxSpeed := maxSpeed * (time - timeToMaxSpeed)

		// Total horizontal distance
		horizontalDistance = distanceAccelerating + distanceAtMaxSpeed
	}

	return horizontalDistance
}

func moveTowardsPlatform(enemy *Enemy, platform Platform) {
	// Adjust bot's velocity to move towards the platform
	direction := rl.Vector2Subtract(rl.NewVector2(platform.Rect.X, platform.Rect.Y), enemy.Position)
	dirX := direction.X / abs(direction.X)
	enemy.Velocity.X += dirX * Acceleration
}

func applyGrenadeForce(grenade *Grenade, player *Player, enemies []Enemy) {
	// Apply force to player
	playerDist := distance(grenade.Position, player.Position)
	if playerDist < GrenadeRadius {
		force := GrenadeMaxForce * (GrenadeRadius/playerDist - 1)
		direction := normalizeVector(rl.Vector2Subtract(player.Position, grenade.Position))
		player.Velocity.X += direction.X * force
		player.Velocity.Y += direction.Y * force
		player.OnGround = false
	}

	// Apply force to enemies
	for i := range enemies {
		enemyDist := distance(grenade.Position, enemies[i].Position)
		if enemyDist < GrenadeRadius {
			force := GrenadeMaxForce * (GrenadeRadius/enemyDist - 1)
			direction := normalizeVector(rl.Vector2Subtract(enemies[i].Position, grenade.Position))
			enemies[i].Velocity.X += direction.X * force
			enemies[i].Velocity.Y += direction.Y * force
			enemies[i].OnGround = false
		}
	}
}

// Helper functions
func distance(v1, v2 rl.Vector2) float32 {
	dx := v2.X - v1.X
	dy := v2.Y - v1.Y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func normalizeVector(v rl.Vector2) rl.Vector2 {
	mag := float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y)))
	if mag > 0 {
		return rl.NewVector2(v.X/mag, v.Y/mag)
	}
	return rl.NewVector2(0, 0)
}

func spawnCollectibles(collectibles []Collectible, platforms []Platform) {
	existsExtremeDist := false
	forceExtremeDist := false
	// for each collectible, find a random platform, and place
	// collectible within in a distance band away from the platform.
	for i := range collectibles {
		for {

			var randomPlatform Platform

			if len(platforms) > 0 {
				randomIndex := rand.Intn(len(platforms))
				randomPlatform = platforms[randomIndex]
			}

			// Random position for collectible
			platCenter := randomPlatform.Rect.X + randomPlatform.Rect.Width/2.0

			x := platCenter + (rand.Float32()-0.5)*ArenaWidth
			if forceExtremeDist {

				// 0.01 offset to prevent 0/0 NaN
				dir := (platCenter + 0.1) / abs(platCenter+0.1)
				x = platCenter + dir*(rand.Float32()/2.0+0.5)*ScreenWidth
				existsExtremeDist = true
			}
			y := randomPlatform.Rect.Y - rand.Float32()*300

			// encourage locations requiring complex aerial navigation
			if !collectedOverVoid(platforms, x, y) {
				platformX := collectibleNearest(platforms, x, y).Rect.X + collectibleNearest(platforms, x, y).Rect.Width
				platformY := collectibleNearest(platforms, x, y).Rect.Y
				dist := distance(rl.NewVector2(platformX, platformY), rl.NewVector2(x, y))

				if dist < 500 && (platformY-y > -250) {
					y -= 200
				}
			}

			validPosition := true

			if collectedOverVoid(platforms, x, y) {
				// give a bit more room for navigation, otherwise potentially too difficult to make it back
				if y > ScreenHeight-100 {
					y -= rand.Float32()*200 + 100
				}
				// don't do too many extreme navigation challenges
				if abs(collectibleNearest(platforms, x, y).Rect.X-x) > ScreenWidth {
					if existsExtremeDist {
						break
					}
					existsExtremeDist = true
				}
			}

			// Check if the collectible is on a platform
			collectibleRect := rl.NewRectangle(x, y, 20, 20)

			for _, platform := range platforms {
				if rl.CheckCollisionRecs(collectibleRect, platform.Rect) {
					validPosition = false
					break
				}
			}

			// put at least one risky collectible deep over the void
			if !forceExtremeDist && !existsExtremeDist && i == len(collectibles)-1 {
				validPosition = false
				forceExtremeDist = true
			}

			if validPosition {
				collectibles[i] = Collectible{Rect: collectibleRect, Collected: false}
				break
			}
		}
	}
}

func collectedOverVoid(platforms []Platform, x float32, y float32) bool {
	for _, platform := range platforms {
		if y <= platform.Rect.Y && x >= platform.Rect.X && x <= platform.Rect.X+platform.Rect.Width {
			return false
		}
	}
	return true
}

func collectibleNearest(platforms []Platform, x float32, y float32) *Platform {
	pl := &platforms[0]
	nearestDist := abs(platforms[0].Rect.X - x)
	for _, platform := range platforms {
		if y <= platform.Rect.Y && nearestDist >= abs(platform.Rect.X-x) {
			nearestDist = abs(platform.Rect.X - x)
			pl = &platform
		}
	}
	return pl
}

// abs returns the absolute value of a float32
func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
