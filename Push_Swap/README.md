# Push_Swap

Ce projet de tri a deux programmes écrits en Go : 
- `push-swap` qui reçoit les nombres et affiche les instructions nécessaires pour trier la pile.
- `checker` qui reçoit les nombres et vérifie les instructions du premier programme. Il affiche `OK` si la pile A est bien triée et la pile B vide après les instructions, si ces conditions ne sont pas respectées, il affiche `KO`.

## Prérequis

Go 1.26.8 ou une version compatible avec `go.mod`.

## Utilisation des programmes

```bash
go run ./cmd/push-swap "3 2 1" 
```
Affiche : 
```text
sa
rra
```

```bash
go run ./cmd/push-swap "3 2 1" | go run ./cmd/checker "3 2 1"   
```
Affiche :
```text 
OK
```
