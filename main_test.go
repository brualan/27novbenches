package main

import (
	"testing"
	"sync"
	"runtime"
	"time"
)

type Banner struct {
	ID int64
}

// Бенчмарк для слайса указателей
func BenchmarkSliceOfPointers(b *testing.B) {
	sizes := []int{1, 10, 100, 1000, 10000, 100000, 1000000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Создаем слайс указателей
			banners := make([]*Banner, size)
			for i := 0; i < size; i++ {
				banners[i] = &Banner{ID: int64(i)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sum := int64(0)
				// Итерация по слайсу указателей
				for _, banner := range banners {
					sum += banner.ID
				}
				_ = sum // предотвращаем ошибку компилятора
			}
		})
	}
}

// Бенчмарк для слайса значений
func BenchmarkSliceOfValues(b *testing.B) {
	sizes := []int{1, 10, 100, 1000, 10000, 100000, 1000000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Создаем слайс значений
			banners := make([]Banner, size)
			for i := 0; i < size; i++ {
				banners[i] = Banner{ID: int64(i)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sum := int64(0)
				// Итерация по слайсу значений
				for _, banner := range banners {
					sum += banner.ID
				}
				_ = sum // предотвращаем ошибку компилятора
			}
		})
	}
}

// Бенчмарк для слайса значений с индексом (без копирования)
func BenchmarkSliceOfValuesByIndex(b *testing.B) {
	sizes := []int{1, 10, 100, 1000, 10000, 100000, 1000000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Создаем слайс значений
			banners := make([]Banner, size)
			for i := 0; i < size; i++ {
				banners[i] = Banner{ID: int64(i)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sum := int64(0)
				// Итерация по индексу (избегаем копирования)
				for j := 0; j < len(banners); j++ {
					sum += banners[j].ID
				}
				_ = sum
			}
		})
	}
}

type Result struct {
	BannerID int64
	Valid    bool
}

// ПЛОХО - новая аллокация на каждый запрос
func processBatchNewAlloc(data []Banner) []Result {
	var results []Result // Новая аллокация

	for i, banner := range data {
		results = append(results, Result{
			BannerID: banner.ID,
			Valid:    i%2 == 0,
		})
	}
	return results
}

// ХОРОШО - переиспользование слайса
func processBatchReuse(results []Result, data []Banner) []Result {
	results = results[:0] // Переиспользуем существующий слайс

	for i, banner := range data {
		results = append(results, Result{
			BannerID: banner.ID,
			Valid:    i%2 == 0,
		})
	}
	return results
}

// Бенчмарк с новыми аллокациями (ПЛОХО)
func BenchmarkNewAllocations(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Подготавливаем тестовые данные
			data := make([]Banner, size)
			for i := 0; i < size; i++ {
				data[i] = Banner{ID: int64(i + 1)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Каждый раз новая аллокация
				results := processBatchNewAlloc(data)
				_ = results // предотвращаем ошибку компилятора
			}
		})
	}
}

// Бенчмарк с переиспользованием (ХОРОШО)
func BenchmarkReuseSlice(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Подготавливаем тестовые данные
			data := make([]Banner, size)
			for i := 0; i < size; i++ {
				data[i] = Banner{ID: int64(i + 1)}
			}

			// Инициализируем слайс для переиспользования один раз
			var reusableSlice []Result

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Переиспользуем существующий слайс
				reusableSlice = processBatchReuse(reusableSlice, data)
				_ = reusableSlice // предотвращаем ошибку компилятора
			}
		})
	}
}

// Бенчмарк с переиспользованием и предварительным выделением capacity
func BenchmarkReuseWithCapacity(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Подготавливаем тестовые данные
			data := make([]Banner, size)
			for i := 0; i < size; i++ {
				data[i] = Banner{ID: int64(i + 1)}
			}

			// Предварительно выделяем capacity для избежания grow операций
			reusableSlice := make([]Result, 0, size)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				reusableSlice = reusableSlice[:0] // сбрасываем длину, сохраняя capacity

				// Заполняем слайс
				for j, banner := range data {
					reusableSlice = append(reusableSlice, Result{
						BannerID: banner.ID,
						Valid:    j%2 == 0,
					})
				}
				_ = reusableSlice
			}
		})
	}
}

// Вспомогательная функция для форматирования размера
func formatSize(size int) string {
	switch {
	case size >= 10000000:
		return "10M"
	case size >= 1000000:
		return "1M"
	case size >= 100000:
		return "100K"
	case size >= 10000:
		return "10K"
	case size >= 1000:
		return "1K"
	case size >= 100:
		return "100"
	case size >= 10:
		return "10"
	default:
		return "1"
	}
}

// Глобальный pool для переиспользования слайсов
var resultPool = sync.Pool{
	New: func() interface{} {
		return make([]Result, 0, 1000) // Начальная capacity
	},
}

// Бенчмарк с обычными аллокациями
func BenchmarkWithoutPool(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Подготавливаем тестовые данные
			data := make([]Banner, size)
			for i := 0; i < size; i++ {
				data[i] = Banner{ID: int64(i + 1)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Каждый раз новая аллокация
				results := make([]Result, 0, size)

				for j, banner := range data {
					results = append(results, Result{
						BannerID: banner.ID,
						Valid:    j%2 == 0,
					})
				}
				_ = results // предотвращаем ошибку компилятора
			}
		})
	}
}

// Бенчмарк с использованием sync.Pool
func BenchmarkWithPool(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000, 100000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			// Подготавливаем тестовые данные
			data := make([]Banner, size)
			for i := 0; i < size; i++ {
				data[i] = Banner{ID: int64(i + 1)}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Берем слайс из pool
				results := resultPool.Get().([]Result)
				results = results[:0] // сбрасываем длину

				// Заполняем слайс
				for j, banner := range data {
					results = append(results, Result{
						BannerID: banner.ID,
						Valid:    j%2 == 0,
					})
				}

				_ = results // предотвращаем ошибку компилятора

				// Возвращаем в pool для переиспользования
				resultPool.Put(results)
			}
		})
	}
}

type Data struct {
	values [100]int64
}

// ТЯЖЕЛЫЙ ДЛЯ GC - много указателей
type HeavyStruct struct {
	ref1     *Data
	ref2     *Data
	ref3     *Data
	ref4     *Data
	metadata [50]byte
}

// ЛЕГКИЙ ДЛЯ GC - компактные данные
type CompactStruct struct {
	data1    Data
	data2    Data
	data3    Data
	data4    Data
	metadata [50]byte
}

// BenchmarkHeavyStructAllocation тестирует аллокацию тяжелых структур
func BenchmarkHeavyStructAllocation(b *testing.B) {
	runtime.GC()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		// Создаем структуры с указателями - GC должен отслеживать каждую ссылку
		heavy := &HeavyStruct{
			ref1: &Data{},
			ref2: &Data{},
			ref3: &Data{},
			ref4: &Data{},
		}
		_ = heavy
	}
}

// BenchmarkCompactStructAllocation тестирует аллокацию компактных структур
func BenchmarkCompactStructAllocation(b *testing.B) {
	runtime.GC()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		// Создаем структуры без указателей - GC игнорирует содержимое
		compact := &CompactStruct{
			data1: Data{},
			data2: Data{},
			data3: Data{},
			data4: Data{},
		}
		_ = compact
	}
}

// BenchmarkHeavyStructGC тестирует влияние на сборку мусора
func BenchmarkHeavyStructGC(b *testing.B) {
	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		heavySlice := make([]*HeavyStruct, 0, 10000)

		// Создаем много объектов с указателями
		for j := 0; j < 10000; j++ {
			heavy := &HeavyStruct{
				ref1: &Data{},
				ref2: &Data{},
				ref3: &Data{},
				ref4: &Data{},
			}
			heavySlice = append(heavySlice, heavy)
		}

		// Принудительно вызываем GC для измерения времени
		start := time.Now()
		runtime.GC()
		b.Logf("Heavy GC cycle: %v", time.Since(start))
	}
}

// BenchmarkCompactStructGC тестирует влияние компактных структур на GC
func BenchmarkCompactStructGC(b *testing.B) {
	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compactSlice := make([]*CompactStruct, 0, 10000)

		// Создаем много компактных объектов
		for j := 0; j < 10000; j++ {
			compact := &CompactStruct{
				data1: Data{},
				data2: Data{},
				data3: Data{},
				data4: Data{},
			}
			compactSlice = append(compactSlice, compact)
		}

		// Принудительно вызываем GC для измерения времени
		start := time.Now()
		runtime.GC()
		b.Logf("Compact GC cycle: %v", time.Since(start))
	}
}

// BenchmarkMemoryUsage тестирует использование памяти
func BenchmarkMemoryUsage(b *testing.B) {
	b.Run("HeavyStruct", func(b *testing.B) {
		var heavySlice []*HeavyStruct
		var m1, m2 runtime.MemStats

		runtime.ReadMemStats(&m1)

		for i := 0; i < b.N; i++ {
			heavy := &HeavyStruct{
				ref1: &Data{},
				ref2: &Data{},
				ref3: &Data{},
				ref4: &Data{},
			}
			heavySlice = append(heavySlice, heavy)
		}

		runtime.ReadMemStats(&m2)
		b.Logf("Heavy memory alloc: %d bytes", m2.TotalAlloc-m1.TotalAlloc)
	})

	b.Run("CompactStruct", func(b *testing.B) {
		var compactSlice []*CompactStruct
		var m1, m2 runtime.MemStats

		runtime.ReadMemStats(&m1)

		for i := 0; i < b.N; i++ {
			compact := &CompactStruct{
				data1: Data{},
				data2: Data{},
				data3: Data{},
				data4: Data{},
			}
			compactSlice = append(compactSlice, compact)
		}

		runtime.ReadMemStats(&m2)
		b.Logf("Compact memory alloc: %d bytes", m2.TotalAlloc-m1.TotalAlloc)
	})
}

// BenchmarkGCPressure тестирует нагрузку на GC при частых аллокациях
func BenchmarkGCPressure(b *testing.B) {
	b.Run("HeavyPressure", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Создаем и сразу удаляем много тяжелых объектов
			for j := 0; j < 1000; j++ {
				heavy := &HeavyStruct{
					ref1: &Data{},
					ref2: &Data{},
					ref3: &Data{},
					ref4: &Data{},
				}
				_ = heavy
			}

			// Позволяем GC работать
			runtime.Gosched()
		}
	})

	b.Run("CompactPressure", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Создаем и сразу удаляем много компактных объектов
			for j := 0; j < 1000; j++ {
				compact := &CompactStruct{
					data1: Data{},
					data2: Data{},
					data3: Data{},
					data4: Data{},
				}
				_ = compact
			}

			// Позволяем GC работать
			runtime.Gosched()
		}
	})
}

// BenchmarkRealWorldScenario имитирует реальное использование
func BenchmarkRealWorldScenario(b *testing.B) {
	b.Run("HeavyRealWorld", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Имитация работы с тяжелыми структурами
			objects := make([]*HeavyStruct, 1000)
			for j := range objects {
				objects[j] = &HeavyStruct{
					ref1: &Data{},
					ref2: &Data{},
					ref3: &Data{},
					ref4: &Data{},
				}
			}

			// Работа с объектами
			for _, obj := range objects {
				if obj.ref1 != nil {
					obj.ref1.values[0] = int64(i)
				}
			}

			// Замена некоторых объектов
			for j := 0; j < len(objects); j += 10 {
				objects[j] = &HeavyStruct{
					ref1: &Data{},
					ref2: &Data{},
					ref3: &Data{},
					ref4: &Data{},
				}
			}
		}
	})

	b.Run("CompactRealWorld", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Имитация работы с компактными структурами
			objects := make([]*CompactStruct, 1000)
			for j := range objects {
				objects[j] = &CompactStruct{
					data1: Data{},
					data2: Data{},
					data3: Data{},
					data4: Data{},
				}
			}

			// Работа с объектами
			for _, obj := range objects {
				obj.data1.values[0] = int64(i)
			}

			// Замена некоторых объектов
			for j := 0; j < len(objects); j += 10 {
				objects[j] = &CompactStruct{
					data1: Data{},
					data2: Data{},
					data3: Data{},
					data4: Data{},
				}
			}
		}
	})
}
