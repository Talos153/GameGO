package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
)

// Состояние игры для передачи по сети
type GameState struct {
	Player1HP    int    `json:"p1_hp"`
	Player1MaxHP int    `json:"p1_max_hp"`
	Player1Name  string `json:"p1_name"`
	Player2HP    int    `json:"p2_hp"`
	Player2MaxHP int    `json:"p2_max_hp"`
	Player2Name  string `json:"p2_name"`
	Round        int    `json:"round"`
	YourTurn     bool   `json:"your_turn"`
	Message      string `json:"message"`
	GameOver     bool   `json:"game_over"`
	Winner       string `json:"winner"`
}

// Действие игрока
type PlayerAction struct {
	Attack int `json:"attack"`
	Block  int `json:"block"`
}

// ==================== СЕРВЕР ====================

func startNetworkServer() {
	fmt.Println("\n╔══════════════════════════════════════════════════╗")
	fmt.Println("║         СЕРВЕР PvP - ОЖИДАНИЕ КЛИЕНТА           ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")

	// Создаем игрока-хоста
	fmt.Print("  Введите ваше имя: ")
	var hostName string
	fmt.Scan(&hostName)

	hostPlayer := &Player{
		BaseCharacter: BaseCharacter{
			Name:      hostName,
			HP:        100,
			MaxHP:     100,
			Strength:  15,
			Inventory: starterItems(),
		},
	}

	// Настройка экипировки перед боем
	fmt.Println("\n  Настройка экипировки перед боем:")
	showInventoryMenu(hostPlayer)

	// Запускаем сервер
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		fmt.Println("  Ошибка запуска сервера:", err)
		return
	}
	defer listener.Close()

	fmt.Println("\n  Сервер запущен на порту 8081")
	fmt.Println("  Ожидание подключения клиента...")

	// Принимаем соединение
	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("  Ошибка подключения клиента:", err)
		return
	}
	defer conn.Close()

	fmt.Println("  Клиент подключился!")

	// Получаем имя клиента
	clientNameBuf := make([]byte, 1024)
	n, _ := conn.Read(clientNameBuf)
	clientName := string(clientNameBuf[:n])

	// Отправляем имя хоста клиенту
	conn.Write([]byte(hostName))

	fmt.Printf("\n  👤 Хост: %s\n", hostName)
	fmt.Printf("  👤 Клиент: %s\n", clientName)

	// Создаем игрока-клиента
	clientPlayer := &Player{
		BaseCharacter: BaseCharacter{
			Name:      clientName,
			HP:        100,
			MaxHP:     100,
			Strength:  15,
			Inventory: starterItems(),
		},
	}

	// Начинаем бой
	startNetworkBattle(conn, hostPlayer, clientPlayer, true)
}

// ==================== КЛИЕНТ ====================

func startNetworkClient() {
	fmt.Println("\n╔══════════════════════════════════════════════════╗")
	fmt.Println("║         КЛИЕНТ PvP - ПОДКЛЮЧЕНИЕ                ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")

	// Вводим адрес сервера
	fmt.Print("  Введите адрес сервера (например, localhost:8081): ")
	var serverAddr string
	fmt.Scan(&serverAddr)

	// Создаем игрока-клиента
	fmt.Print("  Введите ваше имя: ")
	var clientName string
	fmt.Scan(&clientName)

	clientPlayer := &Player{
		BaseCharacter: BaseCharacter{
			Name:      clientName,
			HP:        100,
			MaxHP:     100,
			Strength:  15,
			Inventory: starterItems(),
		},
	}

	// Настройка экипировки перед боем
	fmt.Println("\n  Настройка экипировки перед боем:")
	showInventoryMenu(clientPlayer)

	// Подключаемся к серверу
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		fmt.Println("  Ошибка подключения к серверу:", err)
		return
	}
	defer conn.Close()

	fmt.Println("  Подключено к серверу!")

	// Отправляем имя серверу
	conn.Write([]byte(clientName))

	// Получаем имя хоста
	hostNameBuf := make([]byte, 1024)
	n, _ := conn.Read(hostNameBuf)
	hostName := string(hostNameBuf[:n])

	fmt.Printf("\n  👤 Хост: %s\n", hostName)
	fmt.Printf("  👤 Вы: %s\n", clientName)

	// Создаем игрока-хоста
	hostPlayer := &Player{
		BaseCharacter: BaseCharacter{
			Name:      hostName,
			HP:        100,
			MaxHP:     100,
			Strength:  15,
			Inventory: starterItems(),
		},
	}

	// Начинаем бой
	startNetworkBattle(conn, hostPlayer, clientPlayer, false)
}

// ==================== ОБЩАЯ ЛОГИКА БОЯ ====================

func startNetworkBattle(conn net.Conn, hostPlayer, clientPlayer *Player, isHost bool) {
	reader := bufio.NewReader(conn)
	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	round := 1
	gameOver := false

	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("              ⚔  НАЧАЛО PvP БОЯ  ⚔               ")
	fmt.Println("══════════════════════════════════════════════════")

	for !gameOver {
		fmt.Printf("\n══════════════════════════════════════════════════")
		fmt.Printf("\n                    РАУНД %d                    \n", round)
		fmt.Println("══════════════════════════════════════════════════")

		var currentPlayer, otherPlayer *Player

		// Определяем, кто ходит в этом раунде
		if round%2 == 1 { // Нечетные раунды - хост
			if isHost {
				currentPlayer = hostPlayer
				otherPlayer = clientPlayer
				fmt.Println("\n  👤 ВАШ ХОД (вы хост)")
			} else {
				currentPlayer = clientPlayer
				otherPlayer = hostPlayer
				fmt.Println("\n  👤 ХОД СОПЕРНИКА (ожидание)")
			}
		} else { // Четные раунды - клиент
			if !isHost {
				currentPlayer = clientPlayer
				otherPlayer = hostPlayer
				fmt.Println("\n  👤 ВАШ ХОД (вы клиент)")
			} else {
				currentPlayer = hostPlayer
				otherPlayer = clientPlayer
				fmt.Println("\n  👤 ХОД СОПЕРНИКА (ожидание)")
			}
		}

		// Если наш ход
		if (round%2 == 1 && isHost) || (round%2 == 0 && !isHost) {
			// Делаем выбор
			fmt.Println("\n  ⚔  Выберите часть тела для АТАКИ:")
			fmt.Println("     1. Голова")
			fmt.Println("     2. Торс")
			fmt.Println("     3. Ноги")
			fmt.Print("  ➤ ")
			var attack int
			fmt.Scan(&attack)

			fmt.Println("\n  🛡  Выберите часть тела для ЗАЩИТЫ:")
			fmt.Println("     1. Голова")
			fmt.Println("     2. Торс")
			fmt.Println("     3. Ноги")
			fmt.Print("  ➤ ")
			var block int
			fmt.Scan(&block)

			currentPlayer.SetAttack(getBodyPart(attack))
			currentPlayer.SetBlock(getBodyPart(block))

			// Отправляем действие сопернику
			action := PlayerAction{Attack: attack, Block: block}
			encoder.Encode(action)

			// Ждем действие соперника
			var otherAction PlayerAction
			decoder.Decode(&otherAction)
			otherPlayer.SetAttack(getBodyPart(otherAction.Attack))
			otherPlayer.SetBlock(getBodyPart(otherAction.Block))

		} else {
			// Ждем действие соперника
			fmt.Println("\n  ⏳ Ожидание хода соперника...")

			var otherAction PlayerAction
			decoder.Decode(&otherAction)
			otherPlayer.SetAttack(getBodyPart(otherAction.Attack))
			otherPlayer.SetBlock(getBodyPart(otherAction.Block))

			// Делаем свой ход
			fmt.Println("\n  ⚔  Выберите часть тела для АТАКИ:")
			fmt.Println("     1. Голова")
			fmt.Println("     2. Торс")
			fmt.Println("     3. Ноги")
			fmt.Print("  ➤ ")
			var attack int
			fmt.Scan(&attack)

			fmt.Println("\n  🛡  Выберите часть тела для ЗАЩИТЫ:")
			fmt.Println("     1. Голова")
			fmt.Println("     2. Торс")
			fmt.Println("     3. Ноги")
			fmt.Print("  ➤ ")
			var block int
			fmt.Scan(&block)

			currentPlayer.SetAttack(getBodyPart(attack))
			currentPlayer.SetBlock(getBodyPart(block))

			// Отправляем действие сопернику
			action := PlayerAction{Attack: attack, Block: block}
			encoder.Encode(action)
		}

		// Показываем выборы
		fmt.Println("\n················································")
		fmt.Println("              РЕЗУЛЬТАТЫ РАУНДА")
		fmt.Println("················································")
		fmt.Printf("\n  👤 %s:\n", hostPlayer.GetName())
		fmt.Printf("     ⚔ Атакует:   %s\n", hostPlayer.Hit())
		fmt.Printf("     🛡 Защищает:  %s\n", hostPlayer.Block())
		fmt.Printf("\n  👤 %s:\n", clientPlayer.GetName())
		fmt.Printf("     ⚔ Атакует:   %s\n", clientPlayer.Hit())
		fmt.Printf("     🛡 Защищает:  %s\n", clientPlayer.Block())

		// Обрабатываем атаки
		fmt.Println("\n················································")
		fmt.Println("              РЕЗУЛЬТАТЫ АТАК")
		fmt.Println("················································")

		// Атака хоста
		if hostPlayer.Hit() != clientPlayer.Block() {
			damage := hostPlayer.GetStrength()
			clientPlayer.TakeDamage(damage)
			fmt.Printf("\n  ⚔ %s наносит %d урона %s!\n",
				hostPlayer.GetName(), damage, clientPlayer.GetName())
		} else {
			fmt.Printf("\n  🛡 %s блокирует удар %s!\n",
				clientPlayer.GetName(), hostPlayer.GetName())
		}

		// Атака клиента (если жив)
		if clientPlayer.IsAlive() && clientPlayer.Hit() != hostPlayer.Block() {
			damage := clientPlayer.GetStrength()
			hostPlayer.TakeDamage(damage)
			fmt.Printf("  ⚔ %s наносит %d урона %s!\n",
				clientPlayer.GetName(), damage, hostPlayer.GetName())
		} else if clientPlayer.IsAlive() {
			fmt.Printf("  🛡 %s блокирует удар %s!\n",
				hostPlayer.GetName(), clientPlayer.GetName())
		}

		// Показываем состояние
		fmt.Println("\n················································")
		fmt.Println("              ТЕКУЩЕЕ СОСТОЯНИЕ")
		fmt.Println("················································")
		fmt.Printf("\n  👤 %s:\n", hostPlayer.GetName())
		showHealthBar(hostPlayer.GetHP(), hostPlayer.MaxHP, "")
		fmt.Printf("\n  👤 %s:\n", clientPlayer.GetName())
		showHealthBar(clientPlayer.GetHP(), clientPlayer.MaxHP, "")

		// Проверка на окончание игры
		if !hostPlayer.IsAlive() || !clientPlayer.IsAlive() {
			gameOver = true
		}

		round++
	}

	// Объявляем победителя
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("                ⚔  БОЙ ЗАВЕРШЕН  ⚔               ")
	fmt.Println("══════════════════════════════════════════════════")
	if hostPlayer.IsAlive() {
		fmt.Printf("\n  🏆 ПОБЕДИТЕЛЬ: %s (хост)!\n", hostPlayer.GetName())
		fmt.Printf("  💀 ПРОИГРАВШИЙ: %s\n", clientPlayer.GetName())
	} else {
		fmt.Printf("\n  🏆 ПОБЕДИТЕЛЬ: %s (клиент)!\n", clientPlayer.GetName())
		fmt.Printf("  💀 ПРОИГРАВШИЙ: %s\n", hostPlayer.GetName())
	}
	fmt.Println()
}

// Стартовые предметы
func starterItems() []Item {
	return []Item{
		{Name: "Деревянный меч", Type: WeaponType, Attack: 3},
		{Name: "Кожаный жилет", Type: ArmorType, Defence: 2},
		{Name: "Простое зелье здоровья", Type: Consumable, PlusHP: 25},
	}
}
