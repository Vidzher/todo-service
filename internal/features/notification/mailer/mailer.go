package notification_mailer

import (
	"fmt"
	"sync"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type Mailer struct {
	workers int
	wg      sync.WaitGroup
}

func NewMailer(workers int) *Mailer {
	if workers < 1 {
		workers = 1
	}

	return &Mailer{
		workers: workers,
		wg:      sync.WaitGroup{},
	}
}

func (m *Mailer) Send(taskCh <-chan domain_task.Task, sentCh chan<- domain_task.Task) {
	m.wg.Add(m.workers)

	for i := 0; i < m.workers; i++ {
		go func() {
			defer m.wg.Done()

			for task := range taskCh {
				fmt.Printf(
					"Task `%s` with ID %d was sent!\n",
					task.Title,
					task.ID,
				)
				sentCh <- task
			}
		}()
	}

	m.wg.Wait()
}
