package notification_mailer

import (
	"context"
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

func (m *Mailer) Send(ctx context.Context, tasksCh <-chan []domain_task.Task) {
	m.wg.Add(m.workers)

	for i := 0; i < m.workers; i++ {
		go func() {
			defer m.wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case tasks, ok := <-tasksCh:
					if !ok {
						return
					}

					for _, task := range tasks {
						fmt.Printf(
							"Task `%s` with ID %d was sent!\n",
							task.Title,
							task.ID,
						)
					}
				}
			}
		}()
	}

	m.wg.Wait()
}
