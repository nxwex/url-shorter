package storage

import "testing"

func TestURLStorage(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test_storage.json"

	s := NewURLStorage(tmpFile)

	t.Run("Сохранение и получение ссылки", func(t *testing.T) {
		short := "goog"
		long := "https://google.com"

		s.Save(short, long)

		result, exists := s.Get(short)
		if !exists {
			t.Fatal("ошибка: ссылка должна существовать")
		}
		if result != long {
			t.Errorf("ожидалось %s, получено %s", long, result)
		}
	})

	t.Run("Получение несуществующей ссылки", func(t *testing.T) {
		_, exists := s.Get("unknown")
		if exists {
			t.Error("ошибка: exists должен быть false для отсутствующего ключа")
		}
	})

	t.Run("Перезапись существующей ссылки", func(t *testing.T) {
		short := "upd"
		s.Save(short, "https://old.ru")
		s.Save(short, "https://new.ru")

		result, _ := s.Get(short)
		if result != "https://new.ru" {
			t.Errorf("ошибка: ссылка не обновилась, получено %s", result)
		}
	})
}
