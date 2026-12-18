# spin

[![Go Reference](https://pkg.go.dev/badge/code.hybscloud.com/spin.svg)](https://pkg.go.dev/code.hybscloud.com/spin)
[![Benchmarks](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml/badge.svg)](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml)
[![Codecov](https://codecov.io/gh/hayabusa-cloud/spin/graph/badge.svg)](https://codecov.io/gh/hayabusa-cloud/spin)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Verrous tournants et attente adaptative en cas de contention de courte durée en Go.

[English](./README.md) | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | [日本語](./README.ja.md) | **Français**

## Vue d’ensemble

Le consommateur peut avoir à consulter plusieurs fois un indicateur partagé avant qu’une autre goroutine ait fini d’écrire un message. `spin.Wait` adapte l’attente entre deux vérifications. Après de brèves pauses, il rend la main à l’ordonnanceur de Go de plus en plus souvent au fil des tentatives.

Dans une boucle de scrutation bornée, appelez `Pause` entre deux vérifications. Pour différer la tentative suivante, utilisez `Yield`. Pour mettre à jour des données partagées, protégez une courte section critique avec `Lock`.

## Installation

Nécessite Go 1.27 ou une version ultérieure.

```shell
go get code.hybscloud.com/spin
```

## Utilisation

Dans cet exemple, le producteur transmet un seul message. Il écrit `"ping"`, puis met à `true` un indicateur de type `atomic.Bool`. Le consommateur réutilise le même `Wait` à chaque tentative et ne lit le message que lorsque `ready.Load()` renvoie `true`.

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

Deux goroutines utilisent le même verrou pour comptabiliser un paquet de 64 octets et un autre de 128 octets. Au retour de `wg.Wait()`, les compteurs indiquent 2 paquets et 192 octets.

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

## Lock et Wait

- La valeur zéro de `Lock` correspond à un verrou libre. `Lock` ne garantit pas l’équité entre les goroutines. `Try()` tente une seule fois de prendre le verrou. Si cette méthode renvoie `true`, appelez `Unlock()` après la mise à jour. Effectuez les appels bloquants en dehors de la section critique. Pour l’exclusion mutuelle d’usage général, utilisez `sync.Mutex`.
- Chaque goroutine qui scrute la condition utilise son propre `Wait`, initialisé à sa valeur zéro. `WillYield()` indique si le prochain appel à `Once()` appellera directement `runtime.Gosched()`. `Reset()` rétablit le rythme d’attente initial.

## Pause et Yield

La [boucle de scrutation](examples_test.go) vérifie l’indicateur immédiatement, puis après chaque pause, dans la limite de quatre pauses. Le premier appel renvoie `false`. Une fois l’indicateur activé, l’appel suivant renvoie `true` dès la première vérification.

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

Pour différer une tentative, passez une durée à `Yield`. Dans cet exemple, l’indicateur reste désactivé et la deuxième vérification renvoie encore `false`.

```go
var ready atomic.Bool
ok := ready.Load()
if !ok {
	spin.Yield(100 * time.Microsecond)
	ok = ready.Load()
}
fmt.Println("ready", ok)
```

- Sur les architectures disposant d’une implémentation en assembleur, `Pause(n)` répète `n` fois une instruction de pause du processeur. Si l’argument est omis, nul ou négatif, le nombre de répétitions vaut 30. La durée dépend du processeur.
- Si `d` est positif, `Yield(d)` suspend la goroutine pendant au moins `d`. Sinon, la fonction appelle `runtime.Gosched()`. `Yield()` utilise la durée par défaut, initialement de 250 µs. `SetYieldDuration(d)` modifie cette durée pour tous les appels à `Yield()`.

## Plateformes prises en charge

`Pause` est implémentée en assembleur sur `386`, `amd64`, `arm64`, `loong64`, `ppc64le`, `riscv64` et `s390x`. Sur les autres architectures, dont `arm` et `wasm`, chaque appel à `Pause` rend la main une fois en appelant `runtime.Gosched()`.

## Licence

[Licence MIT](./LICENSE)

©2025 [Hayabusa Cloud Co., Ltd.](https://code.hybscloud.com)
