package gui

// run executes fn in a goroutine and logs the result.
func run(log *Log, what string, fn func() error) {
	go func() {
		if err := fn(); err != nil {
			log.Printf("%s: ошибка: %v", what, err)
			return
		}
		log.Printf("%s: готово", what)
	}()
}
