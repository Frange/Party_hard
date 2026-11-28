# Checklist del QA (corta)

Lee también `dev/docs/QA/MEMORIA.md` (criterios fijos y fallos recurrentes).

- [ ] Informe contrastado con `git status` / `git diff --stat`
- [ ] `gofmt -l` (archivos tocados) vacío; `go vet ./game/ .` limpio
- [ ] Tests nuevos y antiguos en verde; sin SKIPPED injustificados; ningún test debilitado
- [ ] Si cambió algo visual, de textos o de traducciones: `go test -count=1 -run TestUITextAudit ./game/` en verde (sin `-short` para el veredicto)
- [ ] Capturas ampliadas con `-shotzoom` de cada pantalla tocada, leídas: nítidas, sin solapes, nada tapado, nada cortado, nada en español en inglés
- [ ] Capturas leídas (con zoom) en ES y EN, 1P y 2P: menú principal, dormitorio, ventana y cama; ninguna borrosa, cortada ni descentrada
- [ ] Texto nítido y centrado en cada captura (nada borroso, nada descentrado ni pegado al borde de su globo) y `go test -count=1 -run 'TestTextCentred|TestTextCrisp' ./game/` en verde
- [ ] Márgenes: capturas de cada pantalla tocada revisadas (nada pegado a otra caja ni al borde) y test de geometría presente
- [ ] `go test -count=1 -run 'Text|Lang' ./game/` en verde
- [ ] Modo de 1 jugador sin cambios; 2 jugadores comprobado si se tocó
- [ ] `assets/progress.json`, `music/`, `imports/`, `intros/` sin tocar; sin datos personales
- [ ] Versión subida (menor x.y.Z / medio x.Y.0 / grande X.0.0) y entrada nueva arriba en `CHANGELOG.md` que coincide con `gameVersion` (`go test -count=1 -run Version ./game/`); tags/commits son del usuario
- [ ] Procesos de prueba muertos y temporales borrados
- [ ] Hallazgos nuevos anotados (fecha) en `dev/docs/QA/MEMORIA.md`
- [ ] NO PASA si la auditoría falla o hay texto borroso/solapado
