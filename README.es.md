# spin

[![Go Reference](https://pkg.go.dev/badge/code.hybscloud.com/spin.svg)](https://pkg.go.dev/code.hybscloud.com/spin)
[![Benchmarks](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml/badge.svg)](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml)
[![Codecov](https://codecov.io/gh/hayabusa-cloud/spin/graph/badge.svg)](https://codecov.io/gh/hayabusa-cloud/spin)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Bloqueos de espera activa y esperas adaptativas para situaciones de contención breve en Go.

[English](./README.md) | [简体中文](./README.zh-CN.md) | **Español** | [日本語](./README.ja.md) | [Français](./README.fr.md)

## Descripción general

Mientras una goroutine termina de escribir un mensaje, el consumidor puede tener que consultar varias veces un indicador compartido. `spin.Wait` regula la espera entre consultas. Empieza con pausas breves y cede la ejecución al planificador de Go con mayor frecuencia a medida que se acumulan los reintentos.

Si limita el número de consultas, puede llamar a `Pause` entre una y otra. Para aplazar el siguiente intento, use `Yield`. Al actualizar datos compartidos, proteja la sección crítica con `Lock` y manténgala breve.

## Instalación

Requiere Go 1.27 o posterior.

```shell
go get code.hybscloud.com/spin
```

## Uso

En este ejemplo se entrega un solo mensaje. El productor escribe `"ping"` y luego establece el indicador de tipo `atomic.Bool` en `true`. El consumidor reutiliza el mismo `Wait` en cada intento y solo lee el mensaje cuando `ready.Load()` devuelve `true`.

```go
var message string
var ready atomic.Bool
go func() {
	message = "ping"
	ready.Store(true)
}()

var wait spin.Wait
for !ready.Load() {
	wait.Once()
}
fmt.Println(message)
```

Dos goroutines usan el mismo bloqueo para contabilizar un paquete de 64 bytes y otro de 128 bytes. Cuando termina `wg.Wait()`, los contadores indican 2 paquetes y 192 bytes.

```go
var mu spin.Lock
var packets, bytes int

var wg sync.WaitGroup
for _, size := range []int{64, 128} {
	wg.Go(func() {
		mu.Lock()
		packets++
		bytes += size
		mu.Unlock()
	})
}
wg.Wait()
fmt.Println(packets, bytes)
```

## Lock y Wait

- El valor cero de `Lock` corresponde a un bloqueo libre. No se garantiza la equidad entre goroutines. `Try()` intenta adquirir el bloqueo una sola vez. Si devuelve `true`, llame a `Unlock()` tras la actualización. Realice las llamadas bloqueantes fuera de la sección crítica. Para la exclusión mutua de uso general, use `sync.Mutex`.
- Cada goroutine que sondea la condición usa su propio `Wait`, inicializado con el valor cero. `WillYield()` indica si la siguiente llamada a `Once()` invocará directamente `runtime.Gosched()`. `Reset()` restablece el patrón de espera inicial.

## Pause y Yield

El [sondeo limitado](examples_test.go) comprueba el indicador de inmediato y después de cada pausa, con un máximo de cuatro pausas. La primera llamada devuelve `false`. Una vez activado el indicador, la siguiente llamada devuelve `true` en la primera comprobación.

```go
var ready atomic.Bool
poll := func() bool {
	for range 4 {
		if ready.Load() {
			return true
		}
		spin.Pause()
	}
	return ready.Load()
}

fmt.Println(poll())
ready.Store(true)
fmt.Println(poll())
```

Para aplazar un reintento, pase una duración a `Yield`. En este ejemplo el indicador sigue desactivado, por lo que la segunda comprobación también devuelve `false`.

```go
var ready atomic.Bool
ok := ready.Load()
if !ok {
	spin.Yield(100 * time.Microsecond)
	ok = ready.Load()
}
fmt.Println("ready", ok)
```

- En las arquitecturas con implementación en ensamblador, `Pause(n)` repite `n` veces una instrucción de pausa del procesador. Si se omite el argumento o se pasa un valor menor o igual que cero, se realizan 30 repeticiones. La duración depende del procesador.
- Si `d` es positivo, `Yield(d)` suspende la goroutine durante al menos `d`. En caso contrario, llama a `runtime.Gosched()`. `Yield()` usa la duración predeterminada, inicialmente de 250 µs. `SetYieldDuration(d)` cambia ese valor para todos los que llaman a `Yield()`.

## Plataformas compatibles

`Pause` está implementado en ensamblador para `386`, `amd64`, `arm64`, `loong64`, `ppc64le`, `riscv64` y `s390x`. En las demás arquitecturas, incluidas `arm` y `wasm`, cada llamada a `Pause` cede la ejecución una vez mediante `runtime.Gosched()`.

## Licencia

[Licencia MIT](./LICENSE)

©2025 [Hayabusa Cloud Co., Ltd.](https://code.hybscloud.com)
