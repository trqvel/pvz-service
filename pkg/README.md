# pkg/cache — generic in‑memory cache

Лёгкая библиотека кэширования для Go с поддержкой `generics`. Реализованы две стратегии вытеснения: LRU и LFU. Подходит для локального кэширования в одном процессе (per‑process cache).

## Интерфейс

```go
type Cache[K comparable, V any] interface {
    Get(key K) (V, bool)
    Set(key K, val V, ttl time.Duration)
    Del(key K)
    Len() int
    Close()
}
```

## Конфигурация

```go
type Config struct {
    Capacity        int
    DefaultTTL      time.Duration
    CleanupInterval time.Duration
}
```

- `Capacity` — максимальное число элементов. При `<=0` ограничение не применяется.
- `DefaultTTL` — TTL по умолчанию, используется когда при `Set` передан `ttl<=0`. Если `DefaultTTL<=0`, запись бессрочная.
- `CleanupInterval` — период фоновой очистки протухших записей. При `<=0` используется `1s`.

## Стратегии

- **LRU** — выселяет недавно используемые элементы. Подходит, когда есть локальность обращений.
- **LFU** — выселяет наименее часто используемые элементы. Полезна при стабильном распределении «горячих» ключей.

Создание экземпляров:

```go
c1 := cache.NewLRU[string, int](cache.Config{Capacity: 1000, DefaultTTL: 30 * time.Second})
c2 := cache.NewLFU[string, int](cache.Config{Capacity: 1000, DefaultTTL: 30 * time.Second})
```

## TTL и протухание

- При `Set(key, val, ttl)` если `ttl>0`, используется он; иначе — `DefaultTTL`.
- Если итоговый TTL `<=0`, запись бессрочная и удаляется только вручную (`Del`) либо по вытеснению политикой.
- Срок действия проверяется на чтении (`Get`) и в фоне «дворником» (janitor).

## Фоновая очистка

Внутри запускается горутина‑дворник, которая раз в `CleanupInterval` удаляет протухшие записи. `Close()` останавливает дворника и безопасен к повторному вызову.

## Сложность операций

- `Get`, `Set`, `Del` — амортизированно O(1).
- Операции потокобезопасны, используется внутренний мьютекс.

## Пример

```go
c := cache.NewLRU[string, []byte](cache.Config{
    Capacity:        10000,
    DefaultTTL:      30 * time.Second,
    CleanupInterval: time.Second,
})

c.Set("k", []byte("v"), 0)
v, ok := c.Get("k")
_ = v
_ = ok

c.Del("k")
c.Close()
```

## Ограничения

- Кэш локальный для процесса и не синхронизируется между инстансами.
- Значения возвращаются по значению либо как ссылочные типы. Если значение изменяется снаружи, это влияет на содержимое кэша.
