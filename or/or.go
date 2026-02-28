package or

// Or объединяет несколько done-каналов в один: результат закрывается,
// как только закроется любой из переданных каналов.
func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	res := make(chan interface{})

	go func() {
		defer close(res)
		switch len(channels) {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-Or(channels[2:]...):
			}
		}
	}()

	return res
}
