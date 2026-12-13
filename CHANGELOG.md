# Registro de cambios de Party Rock!
---

## [v1.9.215] - 2026-12-13 - menor

### Arreglado
- Textos nítidos en cualquier pantalla: el marcador de arriba (nombres, bajas, mensajes, reto, objetivo, tiempo) y los globos de diálogo (los de la fiesta y el del dormilón de la ventana del menú) ya no salen borrosos en pantallas como 3360x2100, 2560x1440, 1920x1080 o 1680x1050. Las letras se pintan al final, sobre la pantalla ya escalada, con un tamaño de píxel entero; la pantalla completa sigue llenándose sin franjas negras.
- Los textos largos del centro del marcador ya no se parten dejando una palabra suelta ("...ni uno en / pie") ni dejan una página con una sola línea: cada frase se reparte en líneas parejas y cabe en su página.

### Cambiado
- Los mensajes del centro del marcador se quedan en pantalla 5 segundos como mínimo (antes 3), más si el texto es largo (5 s por cada dos líneas). Los urgentes pasan primero, no se repiten y, si llegan muchos seguidos, los viejos que ya no son noticia se descartan en vez de acumular retraso.
- QUEDAN, el número de invitados que faltan, es lo más llamativo del marcador: el doble de grande, en una placa oscura con marco del color del estado. El tiempo baja a su fila y las estrellas de policía pasan a la derecha de la palabra QUEDAN.

---

## [v1.9.214] - 2026-12-11 - medio

### Añadido
- La pantalla completa llena de verdad. Viene activada si nunca la elegiste (AJUSTES o F11 para cambiarla). En pantallas 16:10 no queda borde; en 16:9 quedan dos franjas estrechas a los lados.
- En esas franjas caen goteras de sangre según vais matando, y dejan regueros y charcos que se limpian al empezar otra fiesta. Con SANGRE apagada no hay nada.
- Marcador nuevo arriba, en todas las fiestas y sin tapar ni mover el escenario: J1 y J2 en dos filas (corazones, bajas, puntos y lo que os pasa: buscado, herido, disfraz...), un solo mensaje cada vez en el centro, cuántos quedan, el tiempo, las estrellas, el RETO y el objetivo con su nombre y su contador, la "?" y los trofeos.
- El centro del marcador explica el reto y el objetivo al empezar, avisa de cada avance y no quita un texto antes de que dé tiempo a leerlo.

### Cambiado
- Las cinco primeras fiestas vuelven a verse como antes: nada bajado ni recortado, y el jardín trasero de la casa vuelve a ser accesible.
- El aviso de hora de cierre, los corazones, el estado de los esposados y heridos, el cansancio y el contador del Battle Royal ya no se pintan sobre el escenario: están en el marcador.

### Arreglado
- OBJETIVOS > CARRERA: las frases de "Víctimas más matadas" se leen enteras.

---

## [v1.9.213] - 2026-12-10 - medio

### Añadido
- Mando en los menús: en todos los menús y ventanas (menú principal, lista de fiestas, tienda, ajustes, objetivos, escenas, DEBUG, pausa, avisos y pantallas de fin) el stick izquierdo mueve un puntero como el del ratón y el botón de confirmar (X / A) hace clic donde apunta. La cruceta sigue moviendo la selección. El puntero se quita al usar la cruceta, el teclado o el ratón. En partida el stick sigue moviendo al personaje.
- El stick derecho desplaza las listas largas (tienda, vestuario, objetivos y álbum).
- AJUSTES: Pantalla completa SÍ / NO. Se guarda y se aplica al arrancar; F11 cambia la misma opción.
- Franja superior en las cinco primeras fiestas (casa, crucero, Barcelona, estadio y Todos contra ti): el marcador, el reloj, los retos y las bajas de J1 y J2 van en una barra propia y el escenario queda entero por debajo, sin taparse nada.
- Goteras de sangre en el borde de arriba: una con la primera baja y hasta diez, que gotean cada vez más seguido.
- Los cinco personajes de festividad (Papá Noer, Bruja Pirula, Cupito, Doña Comparsa y Don Campanada) tienen un halo propio: resplandor dorado, aureola en el suelo con luces de colores que giran y chispas a los lados. Se ve de día y de noche. Cuando ya no les quedan regalos para ti, queda solo un aro dorado tenue.

### Cambiado
- A los DJ jefes se les puede pegar todo el rato, como a Satán: andando, mientras avisan, mientras atacan y mareados.
- Cada 2 o 3 golpes los DJ reaccionan: se teletransportan (nunca dos veces seguidas), te apartan sin daño y salen corriendo, o corren a otro sitio. Muy de vez en cuando levantan un escudo corto. En mitad de un ataque te apartan, siguen atacando y se van al terminar.
- Doble DJ: lo mismo para los dos; el gemelo de la segunda fase corre, no se teletransporta.
- Los DJ tienen más vida, para que las peleas duren como antes o un poco más: Trencadís 18 golpes, Ventisca y Cellisca 36 en total, Expreso 22, Supernova 44 (con dos jugadores, casi el doble). Cada golpe da menos puntos, así que la pelea paga lo mismo. Con mucha vida, la barra del jefe es continua, con una marca donde empieza cada fase.
- En las cuatro fiestas con jefe, el DJ no cuenta en las bajas (x/N) ni en el marcador, y nunca se le marca como uno de los últimos invitados.
- La sangre en pantalla viene siempre en las fiestas: ya no hay que desbloquearla ni activarla. Se apaga en AJUSTES, caja SANGRE.
- Más sangre en pantalla según las bajas: salpicaduras grandes en las cuatro esquinas, más manchas en los bordes y gotas más visibles.
- El aviso del guardia ya no pone un "!" sobre la cabeza (tapaba las esposas): el aro J1 / J2 del suelo pasa a rojo doble, con la etiqueta en blanco, y parpadea los primeros segundos.
- En las cinco fiestas con franja superior, los muebles, las paredes, el escenario del DJ y las puertas quedan un poco más abajo. El jardín trasero de la casa pasa a ser solo decorado.
- Estación de esquí: fuera la pista rectangular y la bola de nieve que iba sola de lado a lado. En su sitio hay un pinar con muñecos de nieve, bancos y barbacoas.
- Estación de esquí: el objetivo de la medalla ahora es "Fuera de pista": acaba con 3 esquiadores. Las medallas ya ganadas se conservan.
- La patinadora artística sale ya solo en la pista de hockey.
- AJUSTES: la caja de sonido pasa a llamarse SONIDO Y PANTALLA.

### Quitado
- El experimento "Sangre ambiental" de DEBUG, el candado de la sangre en AJUSTES y su aviso de desbloqueo.

### Arreglado
- Con mando no se podía llegar a los trofeos ni al "?" de arriba a la derecha del menú principal. Con la cruceta: ARRIBA desde la primera fila (o DERECHA desde una fila) va al contador; IZQUIERDA / DERECHA pasan entre "?" y contador.
- "Salir del DEBUG" deja el juego como una partida normal: desaparece la fila DEBUG del menú y de la pausa y se apagan sus trucos (el código secreto la vuelve a abrir).
- La sangre de los bordes ya no se pinta encima de los bocadillos.
- DJ Ventisca vuelve a perseguirte sobre la nieve y el hielo: antes apenas se movía del sitio.
- Autopista: los jugadores empiezan abajo y el cartel de inicio ya no los tapa.

## [v1.9.212] - 2026-12-10 - medio

### Añadido
- Secreto: algunos militares y agentes SWAT (1 de cada 3) sueltan una metralleta. Se coge con el botón de acción, dispara sola 3 segundos (10 personas como máximo), se encasquilla y se rompe.
- El jugador avisado por un guardia lleva un "!" rojo sobre la cabeza.
- Cada jugador lleva su marca J1 / J2 pintada en el suelo.

### Cambiado
- La policía ya no se releva: cada pantalla de la campaña tiene un solo tipo, con sus estrellas fijas:
  - Fiestas 1-5: policía local.
  - Fiestas 6-10: FBI.
  - Fiestas 11-15: ejército.
  - Fiestas 16-20: SWAT.
  - Fiesta 21 en adelante: Pawer Rangers.
  - Fuera de la campaña: el tipo más duro que tengas desbloqueado.
- Trofeos de 500 / 1000 / 1500 / 2000 bajas: ahora abren la ficha de cada cuerpo de policía.
- "Bajo el radar" (Autopista) y el reto "Perfil bajo": se fallan si la policía halla 30 de tus cuerpos (antes, al pasar de 2 estrellas).
- El policía en patinete ya no se cansa a pie: su patinete echa humo, se para y te escapas.
- Con dos jugadores, si detienen a los dos la partida termina (cada uno queda en un sitio). Desaparecen las ganzúas de emergencia.
- Guardias: el primer contacto te empuja y te avisa; el segundo es la paliza. El aviso dura toda la fiesta (cada jugador el suyo).
- Las cámaras y el guardia de la linterna ven más lejos y más ancho (un 20 %), con conos más visibles; los militares del modo sigilo, también (un 15 % más lejos y con el cono más ancho).
- Halos de guardias, policías y militares más grandes y visibles.
- DJ Supernova: aguanta 20 golpes (34 con dos jugadores) y ataca más seguido; sus avisos duran lo mismo.
- Los invitados hablan menos: como mucho dos globos de charla a la vez y después al menos 10 segundos de silencio; hablan antes los que están lejos de ti. Las pistas y los avisos salen como siempre.

### Arreglado
- Con las esposas puestas, un segundo disfraz del mismo caso no hacía nada y seguías esposado.
- El preso fugado que se disfraza conserva el traje de rayas.
- El cartel "coger" de un monopatín en el suelo ya no salta de sitio cuando estás quieto.
- El juego descargado arranca siempre con el idioma por defecto (español).

## [v1.9.211] - 2026-12-10 - menor

### Arreglado
- Con dos jugadores, los avisos de interacción ("[E] ..."), los carteles del monopatín/patinete y las marcas J1/J2 ya no se pisan entre sí ni salen de la pantalla.
- Tienda: con el cursor en COMPRAR TODO ya no aparece un segundo cursor en la primera fila.
- Créditos: el interruptor de avisos de versiones nuevas tiene más margen.

## [v1.9.210] - 2026-12-10 - medio

### Añadido
- Aviso de versión nueva: al abrir, el juego consulta las versiones publicadas en GitHub (sin enviar ningún dato) y, si hay una más reciente, pregunta en el menú principal: Actualizar, Ahora no o No avisar de esta versión. No descarga nada sin confirmar.
- La actualización comprueba que la descarga sea correcta, no toca la partida, los ajustes, las fotos importadas ni tus ficheros propios o editados, y si algo falla deja el juego como estaba.
- CRÉDITOS: interruptor "Avisar de versiones nuevas".
- Dos ataques nuevos por cada jefe DJ (mosaico y ecualizador; copo gigante y carámbanos; cambio de andén y paso a nivel; púlsar y anillo de rocas). En DEBUG > JEFES hay una fila "(ataques nuevos)" por jefe.
- Más trucos de monopatín y patinete: Shove-it, Imposible, Avión, Paseo aéreo, Tabletop, Tonel y Pogo (en patinete, Volante loco y Fingerwhip). Cada pulsación da un truco distinto.
- Tab (o Cuadrado en el mando) cambia el marcador de arriba a la izquierda entre grande y pequeño; se guarda.
- En el Vestuario, un clic en el valor de una fila pasa al siguiente.

### Cambiado
- La pareja de DJs de la Estación de Esquí tiene bastante menos vida (con un jugador, 8 golpes cada uno en la fase 1 y 4 en la fase 2; con dos, 14 y 7) y en la fase 2 el gemelo embiste menos seguido.
- Todos los ataques de los DJs, y los de Satán y Satanasa en el Infierno (también las bolas de fuego, los rayos y los diablillos), avisan durante más tiempo antes de golpear.
- Ni los DJs ni Satán y Satanasa (una vez levantados del trono) suben al cuarto superior de la pantalla: se les ve siempre enteros.
- El marcador se oculta bastante antes de que un jugador llegue a él y en su lugar solo queda el contador de bajas (12/60).
- Las pestañas (Ajustes, Tienda y Vestuario, Objetivos, DEBUG) se cambian solo con L1 / R1 (teclado Q / E; Tab donde ya valía) o con un clic; las flechas se quedan dentro de la pestaña.
- COMPRAR TODO es la primera opción de cada lista: el cursor empieza ahí y la pregunta empieza en NO.

### Quitado
- El minimapa (y el modificador "Sin minimapa" del RETO DE HOY).

### Arreglado
- Los guardias de patrulla ya no se quedan clavados contra el personal VIP parado (por ejemplo, en el Cementerio).
- Las fiestas extra (Encuentra al distinto, Todos contra ti, el laberinto y el Battle Royal) ya no tienen zona VIP ni guardias VIP. El reto de hoy no cae en ellas.
- Con dos mandos conectados el ratón vuelve a mandar en los menús: un clic gana a los mandos, un stick descentrado ya no bloquea el desplazamiento de las listas y un clic cancela la espera de tecla o mando en Ajustes.
- Tienda: ya no se puede comprar el último artículo pinchando en el hueco bajo la lista, y las filas se pueden pinchar aunque el cursor esté en COMPRAR TODO.
- El consejo de Murrey vuelve a verse al viajar en coche y en cohete (1 y 2 jugadores) y al llegar a la isla (1 jugador), con frases más cortas, sin parpadeos y solo cuando no hay otro texto que leer.
- La primera frase de Murrey tras perder contra un jefe nombra al jefe correcto.
- A dos jugadores con patín o patinete, los carteles de ayuda y de truco ya no se pisan.
- Dos titulares del periódico: la medalla del asesino de Encuentra al distinto y del Battle Royal (en español) y el de las 3:47 de la madrugada (en inglés).

---

## [v1.9.209] - 2026-12-06 - menor

### Arreglado
- En las animaciones solo se lee un texto a la vez: el rótulo del vuelo a la Isla Nublada y la línea de consejo de Murrey (arriba) se apartan cuando habla un globo.
- Llegada a Isla Nublada: se retira el rótulo 'vuelo sin turbulencias', que no tenía hueco para leerse junto a los globos.

---

## [v1.9.208] - 2026-12-01 - medio

### Wally (ENCUENTRA AL DISTINTO)
- Arreglado: al matar al invitado distinto la partida no terminaba (tras la cámara lenta seguía el juego). Ahora acaba y sale el periódico.
- 30 invitados más (unos 80-90 con 1 jugador, hasta 100 con 2), repartidos siempre separados y que se apartan entre sí al moverse. Es una excepción pedida para esta pantalla al tope habitual de invitados.
- El cuchillo se cansa: cada golpe llena una barra de CANSANCIO (una por jugador, abajo a la derecha); con la barra llena, el jugador queda cansado 3 segundos sin poder golpear. Hay que buscar al distinto en vez de ir uno por uno.
- Cuando los invitados se quedan quietos, la mayoría (70 %) mira de frente (hacia abajo) y el resto en otras direcciones; el distinto sigue la misma regla.
- Ya no vienen asesinos especiales en ENCUENTRA AL DISTINTO, el laberinto, Todos contra ti, el Battle Royal ni el Infierno.

### Jefes y dormitorio
- Dormitorio: el durmiente ya no abraza una segunda almohada (se veía como un objeto raro en la cama). Esa postura ahora es de lado con las manos bajo la cara.
- Jefes DJ: el afro que crecía con cada muerte ha desaparecido. Se mantiene todo lo demás (la pelea se reinicia sola, el jefe recupera la vida, Murrey cada 5 derrotas con pistas y el jefe más suave tras 5 seguidas). El primer golpe del jefe ahora avisa con "¡TE HA DADO!".
- Murrey: reescritas 3 frases de burla de los jefes que hablaban del pelo.

### Animaciones
- Ahora sólo hay UN texto a la vez: cuando alguien habla en un globo, el pie de pantalla (la frase de narración) se aparta y sólo vuelve si tiene un hueco con tiempo de sobra para leerse entero; nunca parpadea. Vale para la intro, los interludios (coche, barca, globo, cohete), los preludios, la llegada en helicóptero, la fiesta de la isla, los finales de la calle, la puerta y la cama, la escena en casa y la invitación, con 1 y con 2 jugadores.
- Intro (1 jugador): el grito "¡¡YA ESTÁ BIEN!!" sale justo después del "¡PAF!" y las dos frases siguientes se retrasan un poco para leerse sin solaparse. El globo "Mi vaso..." desaparece (ya lo dice el pie de pantalla).
- Intro y fiesta de la isla: dos personajes ya no hablan a la vez; si dos globos coinciden sale primero el que empieza antes y el otro espera su turno (o se quita si no le queda tiempo de lectura).
- Cohete con 2 jugadores: se quita un globo repetido ("¿Vale un chicle?") y los globos del guardia y del jugador rojo ya no se pisan.
- En las animaciones el durmiente y el periquito de la habitación ya no hablan por encima de la historia.
- Arreglado: no se dibuja una barra negra vacía al pie de pantalla cuando no toca ningún texto.

### Interfaz
- Con 2 jugadores, la línea de la ambulancia del HUD (Ambulancia: J1 1 · J2 1) va ahora en una caja oscura con borde: se lee bien sobre cualquier fondo y no pisa el resto del HUD.
- Menú de pausa con DEBUG y 2 jugadores: panel 2 px más alto para que no corte las etiquetas J1/J2.

### Interno
- Limpieza interna: retirado código que ya no se usaba (funciones, variables y campos huérfanos y cinco traducciones de frases que ya no salen). El juego se comporta igual.
- Pruebas internas más estables (sin cambios para el jugador).

---

## [v1.9.207] - 2026-11-30 - medio

### Añadido
**Dentro de la partida**
- **Avisos de una sola vez**: cinco consejos cortos que salen la primera vez que te pasa cada cosa, abajo en el centro y sin parar el juego: junto a tu primer cadáver (cómo cargarlo y dónde esconderlo), junto a una trampa (cómo armarla), cuando te ve un testigo (el «!»), cuando salen las esposas (te buscan, no te han detenido) y qué hace de verdad bailar. Nombran tus teclas o los botones de tu mando, valen para 1 y 2 jugadores y no vuelven a salir. Quien ya ha ganado 3 fiestas no los ve.
- **Rótulo de inicio con caja**: el nombre de la fiesta, su tipo y música y ahora también el **objetivo en frase completa** («Objetivo: Esconde 3 cuerpos») van dentro de una caja oscura con borde; ya no caen encima del neón ni de los invitados.
- **Halo del jugador en la oscuridad**: en fiestas de noche y durante un apagón cada jugador lleva un resplandor suave y un anillo de su color (J1 azul, J2 rojo) para no perderse entre la gente.
- **Battle Royal con arena de verdad**: pista con textura y líneas (círculo central, medio campo, áreas, esquinas), bordillo de rayas donde acaba el recinto, grada llena de público, vallas, farolas y primera fila. Sigue sin muros ni escondites.
- **Battle Royal: marcador grande J1 / J2** con flecha y su color encima de cada jugador, siempre visible entre los 600, también en el duelo de 2 jugadores.
**Menús, historia y modos**
- Murrey te pasa la pantalla: si mueres 10 veces en la misma fiesta sin ganarla, al reintentar te lo ofrece con un SÍ / NO
  (NO por defecto). Con SÍ se abre la fiesta siguiente y vuelves a la lista; la fiesta pasada así NO queda ganada (sin medalla,
  sin puntos, sin trofeos, sin récord). Con NO sigues como siempre y te lo vuelve a ofrecer 10 muertes después. No lo ofrece
  contra los jefes, ni en el Infierno, la Isla, los RETOS, el modo aleatorio, el sigilo o el editor. Con 2 jugadores cuenta la
  derrota de la fiesta (los dos caídos).
- Las cuatro fiestas raras (TODOS CONTRA TI, ENCUENTRA AL DISTINTO, LABERINTONTO y BATTLE ROYAL) son pesadillas: llevan la
  etiqueta PESADILLA en su ficha de la lista y, al empezar, una frase del protagonista bajo el cartel del objetivo.
- OBJETIVOS: una línea en la cabecera dice lo que te falta para completar el juego ("Faltan: 319 personajes · 158 de tienda...").
**Sonido, sangre, fallos y copia de la partida**
- **Volumen de MÚSICA y de EFECTOS** en Ajustes (caja SONIDO, columna izquierda): de 0 a 100 % en pasos de 10. Se cambian con ←→, con el botón de confirmar (sube un paso y de 100 vuelve a 0) o con el ratón, y se guardan al momento. La tecla M sigue silenciándolo todo.
- **Interruptor "Mostrar sangre: SÍ / NO"** en Ajustes (caja SANGRE). Con NO no se pintan los charcos ni las gotas de sangre de las fiestas, la sangre ambiental, la transición roja del menú dorado, los goterones y charcos de El Infierno ni las manchas de sangre del periódico y de la carta de la estación. Los cuerpos siguen ahí y la partida es exactamente la misma (testigos, policía, limpiadores y puntos no cambian).
- **Registro de fallos**: si el juego se cierra por un error, deja un fichero `crash.txt` junto al ejecutable con la versión, el sistema, la fecha y el detalle técnico del fallo, para poder enviarlo. Si todo va bien no se crea nada.
- **Copia de la partida en la carpeta de usuario**: cada vez que el juego guarda la partida, los ajustes o el idioma, guarda además una copia fuera de la carpeta del juego (`%AppData%\PartyRock` en Windows, `~/Library/Application Support/PartyRock` en Mac). Al abrir una versión nueva recién descomprimida, que no trae partida, el juego la recupera sola: ya no hace falta copiar ficheros a mano.
- Miniatura de BATTLE ROYAL regenerada (la lista de fiestas mostraba el suelo gris de antes; ahora la arena nueva).

### Cambiado
**Dentro de la partida**
- **Las tres primeras fiestas empiezan con menos gente** (solo en el Modo Básico, es decir, hasta terminar la campaña): FIESTA EN CASA unos 25 invitados, CRUCERO NOCTURNO unos 35 y BARCELONA unos 45; desde la cuarta, como siempre. Con 2 jugadores, la misma proporción. Los taxis, limusinas y demás llegadas respetan ese tamaño, y el contador de bajas, las estrellas, el periódico y la medalla siguen cuadrando. No cambia el RETO DE HOY, el modo aleatorio, el sigilo, el editor ni las pantallas bonus.
- **Policía según la fila de la campaña**: los grupos que has desbloqueado (FBI, militares, SWAT, Pawer Rangers) ya no aparecen todos en las primeras fiestas. Filas 1-4: solo policía local; 5-10: hasta FBI; 11-17: hasta militares; 18-24: hasta SWAT; de la 25 en adelante, todos. El desbloqueo por bajas y OBJETIVOS → POLICÍAS no cambian; fuera de la campaña todo sigue igual.
- **La barra de teclas del inicio** («W/A/S/D mover · Espacio apuñalar…», y las dos líneas de 2 jugadores) deja de salir cuando has ganado 3 fiestas. Los controles siguen en «?» / F1.
- La barra de mensajes de abajo deja 16 px (antes 12) con la barra de teclas y el minimapa.
**Menús, historia y modos**
- Menú principal: el recuadro de arriba a la derecha dice solo "COMPLETADO NN %" (el desglose de lo que falta está en OBJETIVOS).
- Menú principal: el rótulo "MODO BÁSICO" no sale mientras no tengas otro modo; la frase de la habitación se queda.
- Lista de fiestas: en vez de un muro de candados se ven las fiestas abiertas, las 3 siguientes cerradas y una línea "+N más".
  Con todo abierto la lista es la de siempre. Las flechas, el mando y el ratón no pasan por filas que no se ven.
- OBJETIVOS > TROFEOS: los dos números se entienden: arriba "16 / 70 · 8 opcionales" (los que cuentan y los opcionales de 2
  jugadores) y abajo "Trofeo 1/78" (tu posición entre todos: 70 + 8).
- El modo SIGILO de la lista se abre al vencer al segundo jefe (antes pedía ganar todas las fiestas), en las fiestas con
  sigilo que ya tengas ganadas.
- Los interludios de la historia salen ahora tras cada jefe: el coche tras el primero (fila 3), el globo tras el segundo
  (fila 12) y la barca tras el tercero (fila 19); el cohete sigue justo antes de la ESTACIÓN ESPACIAL. Quien ya vio uno no lo
  repite. El texto del coche ya no cuenta fiestas ("Otra fiesta menos...") y sus recuerdos son las tres primeras fiestas.
- Barco pirata: los duelos de insultos tienen frases propias (parodia), ya no las del juego original (lista abajo).
- LEEME.txt: ahora es una hoja corta para testers (qué es, cómo abrirlo, teclas, partida, actualizar, avisar de un fallo).
  El LEEME antiguo completo está en dev/docs/LEEME-historial.txt.
**Ajustes y guardado**
- Ajustes: la columna izquierda tiene ahora tres cajas (IDIOMA, SONIDO y SANGRE); la fila de la sangre ambiental está dentro de la caja SANGRE y queda desactivada cuando "Mostrar sangre" está en NO.
- BORRA TODO borra también la copia de la partida de la carpeta de usuario (la sustituye por la partida vacía).

### Quitado
- El botón de la taza (Ko-fi) del menú principal y su pregunta: el juego no enlaza a ningún sitio. Los créditos lo dicen así y
  la dirección de la página del proyecto queda solo en LEEME.txt.

### Arreglado
**Dentro de la partida**
- El título de la fiesta ya no pisa el cartel «PARTY ROCK!» de la casa ni queda sin fondo sobre los invitados; el aviso de la festividad y el «QUEDAN n» del Battle Royal se colocan 16 px por debajo de la caja nueva.
**Menús, historia y modos**
- Interludio del coche: el nombre del lugar del recuerdo ("ESTADIO"...) se veía tachado por las farolas y a medio fundir; ahora
  se pinta por encima de la calle, más arriba, y entero.
- Varias pruebas internas dependían del orden en que se ejecutan; ya no.
- El interruptor «Mostrar sangre: NO» también cubre ahora los vecinos muertos de la ventana del menú (charco, herida y salpicaduras) y los charcos de los recuerdos de los interludios; los cuerpos y las tiradas de azar no cambian.
- `crash.txt` (el informe de fallos del tester) queda excluido de los zips y de los parches, igual que la partida y los ajustes.

### Textos cambiados (antes → después)
#### Duelos de insultos del barco pirata: antes → después (para revertir alguna si se quiere)
Fichero: game/venueacts_text.go (insultPairs). Cada línea: insulto / réplica.

| # | ANTES (ES) | DESPUÉS (ES) | DESPUÉS (EN) |
|---|---|---|---|
| 1 | ¡Peleas como un granjero! / ¡Qué apropiado! Tú peleas como una vaca. | ¡Luchas como un pastelero! / ¡Qué oportuno! Tú encajas como un merengue. | You duel like a pastry cook! / How fitting. You take hits like a meringue. |
| 2 | Una vez tuve un perro más listo que tú. / Te habrá enseñado todo lo que sabes. | Mi loro tiene más conversación que tú. / Normal: le copias todas las frases. | My parrot makes better conversation than you. / No wonder: you steal all his lines. |
| 3 | Me das ganas de vomitar. / Me haces pensar que alguien ya lo hizo. | Verte me revuelve el estómago. / Y yo que creía que era por tu colonia. | The sight of you turns my stomach. / And I thought it was your cologne. |
| 4 | La gente cae a mis pies al verme llegar. / ¿Incluso antes de que huelan tu aliento? | Las multitudes se apartan cuando paso. / Será que te huelen venir desde lejos. | Crowds step aside when I walk by. / They must smell you coming from afar. |
| 5 | No hay palabras para lo asqueroso que eres. / Sí que las hay, solo que nunca las aprendiste. | No existe palabra para lo torpe que eres. / Existe, pero tiene más de dos sílabas. | No word exists for how clumsy you are. / It exists, but it has over two syllables. |
| 6 | ¡Mi pañuelo limpiará tu sangre! / ¿Al final te dieron el puesto de conserje? | ¡Fregaré la cubierta con tus lágrimas! / ¿Así que por fin te ascendieron a grumete? | I'll mop the deck with your tears! / So they finally promoted you to cabin boy? |
| 7 | He oído que eras un rastrero despreciable. / Lástima que nadie haya oído hablar de TI. | Dicen por ahí que eres un tramposo. / De ti, en cambio, no dice nada nadie. | Word is that you are a cheat. / And about you, no word at all. |
| 8 | No eres rival para mi cerebro, pobre tonto. / Estaría en apuros si alguna vez lo usaras. | Mi ingenio es demasiado rápido para ti. / Pues irá en otro barco: aquí no ha llegado. | My wit is far too quick for you. / Then it sails on another ship: none got here. |

Inglés de ANTES (por si se revierte): 1 You fight like a dairy farmer! / How appropriate. You fight like a cow. · 2 I once owned a dog
that was smarter than you. / He must have taught you everything you know. · 3 You make me want to puke. / You make me think
somebody already did. · 4 People fall at my feet when they see me coming. / Even BEFORE they smell your breath? · 5 There are no
words for how disgusting you are. / Yes there are. You just never learned them. · 6 My handkerchief will wipe up your blood! /
So you got that job as janitor, after all. · 7 I've heard you were a contemptible sneak. / Too bad no one's ever heard of YOU at
all. · 8 You're no match for my brains, you poor fool. / I'd be in real trouble if you ever used them.

#### Otros textos cambiados (antes → después)
- Interludio del coche: "Cinco fiestas menos. Cada una, un poco peor que la anterior." → "Otra fiesta menos. Cada una, un poco peor que la anterior."
- ESCENAS (pistas de las escenas bloqueadas): "El viaje continúa... tras la fiesta número 5." → "...tras el primer jefe." ·
  "Pasada la discoteca hay agua. Y mal humor." → "Tras el tercer jefe hay agua. Y mal humor." ·
  "Más allá de la fiesta número 15 hay cielo. Y poco aire." → "Tras el segundo jefe hay cielo. Y poco aire." ·
  "La última fiesta queda muy lejos... tras la fiesta número 20." → "...tras la penúltima."
- ESCENAS (descripción de la barca): "Cinco fiestas más a la espalda, mala cara y una lancha..." → "Más fiestas a la espalda, mala cara y una lancha..."
- Créditos: "...El enlace a la página del proyecto (Ko-fi) es externo e independiente..." → "...La página del proyecto (su dirección está en LEEME.txt) es externa e independiente..."
- Candado del sigilo: "SIGILO: gana todas las fiestas" → "SIGILO: vence al segundo jefe" (y "SIGILO: gana antes esta fiesta" si el jefe ya cayó pero esa fiesta no está ganada).

### Pendiente de verificar en juego real
- Audio y volumen de MÚSICA y EFECTOS, comprobados solo por código y tests: nadie los ha oído.
- Mando real (avisos de una vez con los botones del mando, selector, SÍ / NO de Murrey).
- Windows real: el programa se ha compilado para Windows pero no se ha ejecutado en un Windows.
- `crash.txt` y copia de la partida en Windows (`%AppData%\PartyRock`): solo probados en Mac y con tests.
- Partidas reales con la rampa de invitados (las fiestas iniciales con menos gente), el tope de policía por fila y los avisos de una vez: bajo `go test` están desactivados salvo en sus propios tests.


## [v1.9.206] - 2026-11-29 - medio

### EL INFIERNO: avisos de ataque en AMARILLO (agente H)
- Los avisos de los ataques de Satán y Satanasa (garra, embestida, abanico de fuego, lluvia de bolas, látigo, imps y golpes de los invitados) iban en rojo sobre un suelo rojizo y apenas se veían. Ahora son **amarillo** de alto contraste: relleno amarillo que sube con el aviso, borde amarillo con sombra oscura debajo y destello amarillo-blanco que parpadea más rápido al acercarse el golpe. El impacto sigue siendo fuego rojo/naranja, distinto del aviso. Se dibujan por debajo de los personajes.
- Mismos tiempos de aviso, recuperación y daño: la dificultad no cambia. Constantes de color y alfas en `hell_warn.go`; tests `hell_warn_test.go` (amarillo, contraste por luminancia contra el suelo del Infierno, alfas crecientes, tiempos intactos, sin rojo de aviso en el código).

### Arreglos (agente F)
- **TODOS CONTRA TI, atasco real con 2 jugadores**: el "colocador" de invitados (`guestsettle.go`) solo conocía a los cazadores del laberinto; en esta fiesta devolvía al centro de su celda a un cazador que rozaba la esquina de un muro, borrándole el camino, y volvía a chocar con la misma esquina para siempre. Ahora ningún cazador de ninguna persecución (laberinto o TODOS CONTRA TI) es recolocado mientras persigue (`chaseBusy`). Antes fallaba 4-5 de cada 15 pasadas del test, ahora 0 de 30.
- **BATTLE ROYAL**: el contador "QUEDAN n" y el marcador de rondas del duelo ya no tapan el título mientras este se ve: van debajo del título con 16 px de margen (1 y 2 jugadores); pasado el título vuelven a su sitio.
- **Globos de diálogo**: ahora guardan 16 px de margen con los bordes izquierdo y derecho de la pantalla (antes 2 px: el bocadillo de la gallina nacía pegado al borde).
- **Tienda**: al comprar un objeto, el cursor lo sigue hasta su nueva posición en CONSEGUIDOS (antes se quedaba en la misma fila).

## [v1.9.205] - 2026-11-27 - medio

### Sangre ambiental (agente B2, rehecha)
- **Rehecha** la sangre ambiental del experimento de DEBUG (ya no hay manchas grandes en las esquinas ni "con 3 invitados"). Ahora **cada muerte de invitado es UNA gota** fina (1-2 px de ancho, 4-6 de alto) que cae desde arriba del todo, en una x aleatoria y a su velocidad, y se salpica al llegar abajo; tope de **40 gotas a la vez** (las demás esperan turno), sin colisiones y dibujadas **debajo del HUD**, rótulos y bocadillos. En los **bordes** va creciendo un **marco de sangre** (manchas, chorretones desde arriba y los lados, charcos abajo, gotitas sueltas) con las muertes acumuladas de la fiesta: nada al principio y el marco completo a las 60 muertes; nunca entra más de 40 px y no toca el centro. Píxel art nítido (píxeles enteros, sin suavizado), rojo oscuro con variación. Funciona en todas las fiestas jugables (1 y 2 jugadores) y en la ROYALE (cuenta sus muertes con el mismo tope); no sale en menús, finales, cinemáticas, EL INFIERNO ni en el duelo de la ROYALE. Fuente propia de azar (no toca `g.rng`), reservas fijas y sin asignaciones por fotograma. Archivo nuevo `blood_ambient.go`.
- **Se desbloquea ganando TODOS CONTRA TI** (`bloodUnlocked()`, que hoy lee `g.huntedWon()`; una sola línea para cambiarlo). Una vez desbloqueada hay un interruptor en **AJUSTES** (columna izquierda, bajo el idioma): "SANGRE AMBIENTAL: SÍ/NO" (por defecto SÍ; `ambient_blood` en settings.json, los archivos antiguos siguen valiendo). Mientras está bloqueada, la caja sale con candado y "se desbloquea ganando TODOS CONTRA TI" (ES/EN). Al desbloquearla, un aviso de Murrey una sola vez en el menú (`blood_notice` en settings.json).
- DEBUG > REGLAS "Sangre ambiental (experimento)" la fuerza sin desbloquear; bandera de captura `-blooddemo N` (N muertes simuladas; N<0 simula bloqueada); `-goretest` desaparece (`-goretoast` sigue). Tests en `blood_ambient_test.go`.

### Cambiado
- **LABERINTONTO, 3 corazones** por jugador (antes 5) y perseguidores más a saco: más velocidad (40 a 50), oídos más largos, gritos que despiertan a más gente, menos pausa tras cada golpe, oleadas más seguidas (5 s + 40 s pasan a 3 s + 28 s), más cazadores a la vez (5, y 7 con dos jugadores; antes 3 y 4) y el DJ da la alarma desde más lejos. Siguen sin ver ni oír a través de los setos, y el DJ sigue siendo ganable. El HUD de corazones se adapta solo.
- **TODOS CONTRA TI, 3 corazones** (antes 5), cazadores más rápidos (42 a 50), que te ven desde más lejos que en ninguna otra pantalla (215 px, nunca a través de muros) y oleadas cada 14 s en vez de 22 s; la primera sigue siendo de solo 3 cazadores a la vez para que un novato la gane.
- **TODOS CONTRA TI pasa a la FILA 5** de la lista (antes la 26): las filas 5 a 25 bajan un puesto (circuito 6, Miami 7, Guadalajara 8, toros 9, banco 10, Las Vegas 11, esquí 12... cementerio 26) y de la 27 en adelante no cambia nada. Los jefes se mueven con la regla: ESTACIÓN DE ESQUÍ pasa a la fila 12 y ESTACIÓN DE TREN a la 19 (Barcelona, fila 3, y la estación espacial, fila 29, igual). Ninguna fiesta cambia de índice: `won_N`, medallas, álbum y trofeos no se tocan. **CampaignRev 10**: migración de guardados (`migrateRev10`), idempotente; quien tenía abiertas 5 filas o más encuentra TODOS CONTRA TI abierto y no pierde ninguna fiesta; quien ya la había ganado la conserva; quien tenía menos de 5 la encuentra al ganar la fila 4. Tests `TestMigrateRev10KeepsSaves` y `TestHuntedIsRow5AndTheRowsMovedOneDown` (guardados de rev 9, 8, 7 y 0).
- `g.huntedWon()`: TODOS CONTRA TI ganada al menos una vez (para desbloquear después la sangre ambiental).

### Patinete / skate / scooter robado (agente S)
- **Golpe SIN bajarte** (corrige la 1.9.204): atacar montado balancea la tabla (mismo golpe que el cuchillo: misma letalidad, alcance corto y cooldown) y sigues montado y en movimiento; se ve el arco del golpe y la tabla cabecea. El atropello sigue solo aturdiendo. **Bajarte: la tecla de BAILAR (F / "/")**; la tabla queda a tus pies y se recoge con E.
- **Catalogo de trucos** (skate_tricks.go), pocos puntos y con tope: E en el suelo = ollie (junto a banco/barandilla/bordillo, grind: ciclo grind, 50-50, boardslide, tail slide, nosegrind); CORRER+E en el suelo = manual (en marcha) o nose manual (parado); en el aire E encadena giro 360, grab, 540, 720 y CORRER+E encadena kickflip, heelflip, mortal atras, mortal adelante (en patinete: tailwhip, barspin, sin manos). Cada truco tiene su animacion (tabla que gira/cabecea, rider que gira, mortales con el cuerpo girando en 12 pasos nitidos) y su cartel con el nombre (ES/EN, nitido, centrado y dentro de la pantalla).
- **Puntos modestos**: 5 a 20 por truco (antes 15/25/40), combo maximo x3 (antes x5) y **tope de 100 puntos de trucos por jugador y fiesta** (pasado el tope sale el nombre sin puntos). Cada truco de aire alarga el salto (hasta 2,6 s).
- Pista de controles sobre la cabeza al montar (alterna "E: truco / golpe / bajar" y "E: ollie / giros / CORRER+E: flips") y la ayuda (F1) lo dice en la fila de Bailar.
- **Policia en patinete electrico mas rapido que tu**: 98 (antes 88, mas lento que tu 92) = 1,065x como a pie (78 contra 74); el bonus de truco baja de x1,12 a x1,05 (96,6) para que un truco no te deje por delante. En linea recta te alcanza.
- **Finales con ninos**: cada vez que sale la ultima tarjeta los tres chavales empiezan por un truco distinto de su repertorio (kickflip, manual, mortal, giros...); en las calles de las fiestas suman grab, mortal atras y 540 a sus trucos.

### BATTLE ROYAL (antes ROYALE, agente R)
- **Nombre nuevo: BATTLE ROYAL** (ES y EN igual): selector, cartel, prensa, medalla, pistas y frases de local. Miniatura del selector rehecha: multitud masiva con el nombre encima.
- **600 invitados** (`royaleCount`, excepcion explicita del usuario al tope 65-70). Rendimiento medido (`-gamebench 300`, macOS): 600 = update 0,46 ms / dibujo 6,56 ms por fotograma; 400 = 0,31 / 4,66 ms; 300 = 0,25 / 4,17 ms (peor fotograma de dibujo 11-13 ms puntual). No hizo falta optimizar.
- **Mas a saco**: todos van a por el MAS CERCANO (invitado o jugador, sin sesgo), sin dudar (fuera el 40% de "no ahora"), golpe en 0,12-0,24 s (antes 0,35-0,65), recuperacion 0,35-0,6 s (antes 1,1-1,7), velocidad 48-64 (antes 30-44), aciertan el 85% (antes 60%), mas alcance. Cuando quedan 20 o menos, todos van directos a los que quedan. Para que 600 no caigan en segundos, cada uno aguanta 16-20 golpes: sin jugador de por medio, de 600 a 20 en unos 45 s.
- **3 corazones** por jugador (antes 5).
- **Anti-escondite ("gallina")**: >4 s en la zona de ~80 px de una esquina, a <=40 px del borde o parado 8 s sin pelear, y 10 invitados cercanos van a por ti en bloque (7 s), con 3 bocadillos de 12 frases (ES/EN, `locales.json` > `gallina_battle_royal`); enfriamiento 10 s; no salta si estas peleando (golpe dado o recibido en los ultimos 3 s) ni en el duelo.
- **Recinto sin muros**: ni muros, ni vallas, ni mobiliario ni props (nada donde esconderse); solo una linea fina en el suelo. Limite invisible (solidos + `royaleClamp` al final de cada fotograma) que bloquea a jugadores e invitados.
- **BUG: el personaje se salia del recinto**: el empujon de los golpes y del duelo comprobaba solo el punto final y saltaba la valla fina; ahora avanza a pasos de 3 px (`royaleSlide`) y hay clamp duro. Tests: `royale_bounds_test.go` (30000 empujones, 45 s de andar con 2 jugadores sin clamp, pasos gigantes) y `royale_hide_test.go`.
- Bandera de depuracion `-royaleat x,y` y `-kind royale` (capturas).

## [v1.9.204] - 2026-11-27 - medio

### Añadido
- **Patinete/skate golpea y mata**: pulsar atacar montado ya no solo te baja: te bajas y GOLPEAS con la tabla (arma improvisada). Es el mismo golpe que el cuchillo (misma letalidad, mismo alcance corto, misma animación y sonidos). El patinete queda en el suelo a tus pies y se puede recoger con E (como antes). El atropello al ir montado sigue aturdiendo sin matar. Test `TestSkateAttackSwingsTheBoardAndKills`.
- **DOBLE DJ en la ESTACIÓN DE ESQUÍ (jefe)**: ahora son gemelos, DJ VENTISCA (parka blanca) y DJ CELLISCA (parka roja), cada uno con el DOBLE de vida del jefe anterior (20 golpes; 34 con 2 jugadores). FASE 1: se turnan; mientras uno pelea con sus ataques de siempre, el otro está en la cabina con focos que barren el suelo (aviso pálido y luego disco brillante que daña como un golpe del jefe), láseres con línea parpadeante de aviso y luces de colores. Cambian tras 3 golpes recibidos o 18 s (se disuelven en humo). Un DJ sin vida queda desplomado en la cabina; cuando caen los dos, la música se apaga unos segundos ("¿Se acabó?"). FASE 2: reaparecen los dos con el 40 % de la vida cada uno, canción nueva, y ya no vuelven a la cabina; uno conserva todos sus ataques y el otro embiste (línea y círculo rojos de aviso, luego aturdido), a la vez que el primero prepara un ataque (ataque combinado). Se gana al caer los dos. Dos barras de vida arriba (una por DJ). Mantiene avisos, aturdimientos, reinicio de la pelea al morir, afro y Murrey (con pistas nuevas). DEBUG > JEFES: fila "(fase 2)". Tests en `boss_twin_test.go`.
- **LABERINTONTO, cartel de objetivo**: al entrar desde el menú o la campaña salen letras grandes y nítidas ("MATA AL DJ", ES+EN) unos 2,8 s, con el juego parado; se salta con la tecla de acción (cualquiera de los dos jugadores). No sale al reintentar tras morir ni con R.
- **LABERINTONTO, 5 corazones** por jugador (antes 3; en v1.9.205 vuelven a ser 3); el HUD se ensancha sin salirse ni solaparse en 1 y 2 jugadores.
- **MODO SIGILO rehecho y en el selector de niveles**: solo se abre cuando has ganado TODAS las fiestas de la campaña (el laberinto bonus no cuenta) y, de primeras, solo en 2 fiestas sin jefe ni mecánica rara: **FIESTA EN CASA (fila 1)**, la única con paredes y habitaciones de verdad (cobertura y pasillos para cinco patrullas), e **ITALIA (fila 14)**, hacia el medio de la lista, plaza con muchos obstáculos y ningún giro de nivel (el resto de plazas abiertas dejaban los conos sin ninguna cobertura, y las demás tienen jefe, tráfico, trenes, hielo, casino o mareas). En esas dos fichas aparece el botón **F: MODO SIGILO** (con candado y "SIGILO: gana todas las fiestas" mientras no esté abierto); la lista es una constante pequeña (`sthLevels`) fácil de ampliar. La partida de sigilo no guarda nada y devuelve el progreso tal cual al salir; DEBUG y la bandera `-stealth` siguen como atajo (`-sthunlock` abre el botón para pruebas).
- **Cartel "MODO SIGILO"** al entrar (grande, nítido y centrado, con el objetivo; 3 s, se salta con la tecla de acción; el juego está parado mientras sale). No sale al reintentar tras morir o ser capturado.
- **5 SOLDADOS siempre** (en 1 y 2 jugadores) en lugar de policías y guardias: uniforme de camuflaje, casco y fusil, sprite procedural propio. Son inmunes (el golpe no les hace nada y solo hace ruido y te delata), cada uno con su zona de seguridad y su ronda. Cuando alguien (invitado, cámara o soldado) te detecta, el soldado más cercano corre a la zona del aviso como mínimo. **ALERTA ROJA**: los cinco te buscan por sectores y giran la cabeza el doble de rápido; **PRECAUCIÓN (amarillo)**: menos activos (un cuerpo encontrado también la abre); **VERDE**: vuelven a sus zonas y patrullan normal. Hablan por **walkie-talkie** (burbujas breves con icono de radio, "¡Última posición: zona norte!") y comparten la última posición conocida. En alerta, el soldado que te alcanza te captura. Los conos de visión se ven y son más largos que los de los antiguos guardias.
- **Sospecha de la caja**: si te ven moverte con la caja puesta, aparece un "?" que se llena y acaba quitándotela (rota unos segundos, sin ser detección por sí sola).
- **Menú de pausa con DEBUG**: si el modo debug está activado (código secreto, bandera o fichero developer) la ventana de pausa de una fiesta muestra una fila DEBUG entre AJUSTES y SALIR (la ventana crece con márgenes de 16 px); sin debug queda idéntica, con 3 filas. Abre una lista propia (INVENCIBLE sí/no, MATAR A TODOS, GANAR LA FIESTA, PERDER LA FIESTA, ATRÁS; Esc vuelve a la pausa) sobre la misma fiesta cargada y parada, sin recargar nada. Al usar una acción que toca el progreso se congela y, al volver al selector o al menú, se restaura la copia: nada se guarda (pause_debug.go).
- **ROYALE**, nueva fiesta bonus: 300 personas en una plaza abierta, todos contra todos (los invitados se pelean entre sí y también te atacan), sin policía ni sirenas; hay que ser el último en pie. 5 corazones por jugador; cartel "SOBREVIVE" (ES+EN, 2,8 s, saltable, no al reintentar) y contador "QUEDAN n". Es una PRUEBA y una excepción explícita al tope de 65-70 invitados (constante `royaleCount`, bajable a 200 o 100). Rendimiento: rejilla espacial, decisiones con presupuesto por fotograma y muertes ligeras.
- **ROYALE, duelo de 2 jugadores**: si los dos últimos vivos son los dos jugadores, se despeja la plaza y luchan estilo Street Fighter: "ROUND n" y "¡LUCHA!" (1,5 s sin moverse), 5 corazones cada uno, cada golpe quita 1 y lanza al otro 56 px con un aturdimiento breve (nunca un golpe encadenado); mejor de 3 rounds.
- **ENCUENTRA AL DISTINTO**, nueva fiesta bonus (plaza abierta): unos 65 invitados vestidos IGUAL (el mismo personaje, distinto en cada partida) menos UNO con un detalle pequeño distinto (zapatos, gorro, gafas o barba, al azar). Hay que matar a ese. A los demás se les puede pegar: no mueren (un "bloop" y un pequeño empujón, sin transparencia ni tinte). Cartel de objetivo previo (ES+EN, ~2,8 s, saltable) y, tras un minuto sin acertar, una pista ("mira los pies", etc.).
- **TODOS CONTRA TI**, nueva fiesta bonus: todos los invitados te persiguen en 4 oleadas escalonadas (cada vez más perseguidores a la vez, sin ver a través de los muros), sin policía, 5 corazones por jugador; se gana matándolos a todos. Cartel de objetivo previo.
- **Tres fiestas bonus nuevas en la lista (CampaignRev 9)**: ENCUENTRA AL DISTINTO, ROYALE y TODOS CONTRA TI no cuentan para "Veterano"/"Imbatible" ni para abrir el MODO SIGILO; sí para completado, medallas y lista. Van entre fiestas normales, nunca pegadas a un jefe, al laberinto ni entre sí, y siempre antes de la ESTACIÓN ESPACIAL. Los guardados se migran sin perder nada (la estación mueve su victoria al nuevo índice; las nuevas se abren si ya habías pasado la fiesta que las sigue). El selector pasa a 11 filas por columna.
- **Tienda en orden alfabético**: dentro de cada lista, las cosas por conseguir salen ordenadas por el nombre que se ve en el idioma activo (sin distinguir mayúsculas ni acentos, "ñ" tras "n"; ES y EN). Debajo, tras una línea separadora, las que ya tienes (también alfabéticas), con la etiqueta "CONSEGUIDOS: N" / "OWNED: N". Comprar una cosa la baja a esa sección; el cursor se queda en la fila (ahora la siguiente por comprar). Los ids, lo comprado y lo puesto no cambian ni se toca el guardado.
- **"Calvo con melena" sí estaba**, pero perdido en la lista de ACCESORIOS (85 cosas mezcladas por precio, puesto 43). Ahora queda pegado a "Calvo", y las listas largas llevan barra de desplazamiento. Test que recorre todas las listas y comprueba que cada cosa es alcanzable y se dibuja. Bandera de pruebas `-shopsel N` / `-shopown`.

### Cambiado
- **LABERINTONTO, persecución sin ver a través de los setos**: el oído cuenta solo por camino corto del pasillo (110 px) y el grito de aviso ya no atraviesa los setos (hace falta línea de visión). Máximo 3 perseguidores a la vez (4 con 2 jugadores), entrando de uno en uno cada 2,5 s; el resto sigue deambulando y se une cuando alguien se rinde o muere. Sigue siendo posible ganar matando al DJ.
- **LABERINTONTO, miniatura del selector muy desenfocada** (solo la del laberinto): se ven los colores, no el trazado.
- **Solo caja y cuchillo**: en el modo sigilo no hay trampas, veneno, trajes ni escondites (se quitan del nivel, las teclas no hacen nada y la ayuda no los lista). La caja ya no funciona con ninguna alerta (roja ni amarilla): se cae al saltar y no se puede poner hasta volver a verde.
- Más gente: 36 invitados (antes 24); con 2 jugadores, 52, con las mismas reglas que con uno (el señuelo de ruido solo mueve soldados).
- No hay policía en el modo sigilo: un testigo que "llama" solo avisa a los soldados.

### Arreglado
- **LABERINTONTO, atascos**: los perseguidores se quedaban quietos contra los setos (el recolocador de invitados les borraba el camino cada fotograma y la línea recta rozaba las esquinas). Ahora no se les recoloca mientras cazan, la línea debe caber con la caja de los pies, se deslizan por ejes y, si no avanzan, se empujan al centro de su celda. Test con 30 semillas.

---

## [v1.9.203] - 2026-11-27 - medio

### Añadido
- **LABERINTONTO**, nueva fiesta (fila 21 de 26, entre Fiesta en la azotea y Barco pirata): laberinto de setos distinto cada vez, niebla circular (solo ves un círculo a tu alrededor; uno por jugador en 2P), todos los invitados te persiguen en oleadas por los pasillos y hay que matar al DJ de la salida; 3 corazones, atajos que se abren, linternas y botiquines. Banderas de prueba: `-mazeseed`, `-mazenofog`, `-mazeat`, `-mazewaves`, `-mazep2at`. Persecución colectiva reutilizable (`chase_crowd.go`).
- **Modos por festividad** (~22% de las partidas normales): Navidad, Halloween, San Valentín, Carnaval y Año Nuevo con decorado, disfraces en invitados y jugadores, mensaje de inicio y un personaje especial (Papá Noer, Bruja Pirula, Cupito, Doña Comparsa, Don Campanada) que reparte regalos (caramelos, impunidad corta o disfraz). Misma pantalla para progreso y trofeos; no sale en pantallas con jefe, estación final, Isla, Infierno, sigilo ni reto de hoy. DEBUG: fila "Festividad (próxima partida)" y bandera `-festival`.
- **Patinete / skate**: los niños sueltan su skate/patinete al morir o quedar aturdidos; cógelo con E y móntalo (más rápido que correr, menos que un niño); trucos con E (ollie, giro 360, grind) con combo y puntos; el atropello aturde sin matar ni dar estrellas; la policía te persigue en patinetes eléctricos mientras vas montado. DEBUG: "Ir siempre en patinete" y bandera `-skatedemo`.
- **Títulos de arranque**: 30 títulos aleatorios (15 gags nuevos) y "Party Hard" exacto en tributo y créditos (ya constaba en la 1.9.202).

### Cambiado
- La Estación Espacial pasa al índice 28 (CampaignRev 8): las partidas guardadas se migran solas y conservan todo; el laberinto aparece abierto y sin ganar. El laberinto cuenta para completado, medallas y lista, pero no para los trofeos Veterano/Imbatible (fiesta "bonus").

### Arreglado
- Pruebas: `TestMenuMarginsLogoAndBack` ya no falla según el orden (-shuffle) por invitados de prueba sin charset en el juego compartido.

---

## [v1.9.202] - 2026-11-26 - medio

### Añadido
- **30 títulos de arranque aleatorios**: la pantalla de título ahora tiene 30 variantes (se añaden 15 gags nuevos, del 16 al 30) y sale una distinta en cada arranque, sin repetir la anterior.

### Cambiado
- **Tributo y créditos**: "Party Hard" se escribe exacto en la línea de tributo y en los créditos.

---

## [v1.9.201] - 2026-11-26 - medio

### Añadido
- **30 títulos de arranque aleatorios**: cada vez que se abre el juego sale uno distinto (nunca repite el anterior). Los 15 nuevos son pequeños gags (piñata, tarta de cumpleaños, ovni que abduce a un invitado, tragaperras, malabarista, DJ, cáscara de plátano, hombre bala, pizzero, público con mecheros, conga de pingüinos, robot bailarín, guerra de tartas, champán y fantasmas con matasuegras) que no tapan el logo, el subtítulo ni el tributo. En DEBUG hay una pestaña TÍTULOS para verlos y la bandera `-titlevar N` (1-30) fuerza uno.

### Cambiado
- **Jefes**: quitados los carteles "PROTEGIDO" y "Quedan" que tapaban el escenario.
- **Menú**: el texto del modo se centra sobre un eje común.
- **2 jugadores**: la nota "doble de caos" se parte en 2 líneas; el rótulo del Infierno en 2J va en una caja sobre el suelo.
- **Dormitorio**: los globos tienen más aire y se dibujan en píxeles enteros; la almohada abrazada está redibujada; el radiador queda oculto salvo con DEBUG visible.
- **Título de arranque**: traducido (ES/EN) y con una línea de tributo.
- **Créditos y ajustes**: el texto usa "Party Hard" como título homenajeado.
- **LEEME**: sin la sección de parches.

### Arreglado
- **Títulos 5, 6, 8 y 12**: ya no tapan el subtítulo.
- **Pruebas**: tests que dependían del orden y tests colgados con jefes (killAll con tope; la campaña de jefes se desactiva en los ayudantes de test); `TestTestsRestoreLanguage`.
- **Versión**: el número de parche admite tres cifras (1.9.2 < 1.9.201).

---

## [v1.9.2] - 2026-11-25 - menor

### Añadido
- **Pruebas de centrado y nitidez** del menú y del dormitorio (`textfix_test.go`): el texto del modo y los globos quedan centrados y en píxeles enteros.

### Cambiado
- **Menú / dormitorio**: el texto del modo (nombre, eslogan y mensaje) se centra sobre un eje común con 1 y con 2 jugadores.
- **Globos del dormitorio y de la ventana**: la caja se dibuja en píxeles enteros para que el texto salga nítido.
- **Almohada abrazada de la cama**: redibujada para que se lea como una almohada.

### Arreglado
- **Jefes (DJ de campaña)**: quitados los carteles grandes "PROTEGIDO" y "Quedan N" que tapaban el escenario.

---

## [v1.9.1] - 2026-11-20 - menor

### Añadido
- **Jefe DJ de BARCELONA (prueba, apagado)**: fila "Jefe DJ (prueba): Barcelona" en DEBUG > FIESTAS y banderas `-boss barcelona` / `-bossdeaths N`; con ellas apagadas BARCELONA queda idéntica. La cabina (centrada, sobre una plataforma con vallas y escudo) protege al DJ TRENCADÍS hasta que mueren todos los invitados; entonces salta y hay que vencerlo (10 golpes, 3 fases con canción propia, 5 ataques con aviso y aturdimiento después). Cada muerte te pone un afro más grande (6 tallas), Murrey aparece cada 5 derrotas con una pista y tras 5 seguidas el jefe es algo más suave; sirve con 2 jugadores. Marco genérico en `boss_*.go` para los jefes de las demás fiestas.
- **El Infierno en 2 jugadores**: dos tronos (rojo para Satán, rosa para Satanasa, su pareja) y dos jefes con vida propia (20 golpes cada uno) que se turnan para atacar; Satanasa no embiste, lanza un látigo de fuego en 3 carriles y es algo más rápida. Mismas reglas de golpes por jugador (esqueleto y luego muerte), el compañero levanta al caído quedándose a su lado 2,5 s (una vez), y si caen los dos se reinicia. Al vencerlos a ambos, cada jugador se sienta en su trono (rojo y rosa) y el final acaba en el menú oro. Se juega desde la oferta de Murrey/lista con el interruptor de 2 jugadores y desde DEBUG > INFIERNO. Con 1 jugador todo sigue igual.
- **Satán mejorado (prueba, apagado)**: fila "Satán mejorado (prueba)" en DEBUG > INFIERNO (bandera `-hellv2`; con ella apagada la pelea es idéntica a la de siempre): cada 5 golpes se teletransporta entre humo y llamas (marca violeta 0,6 s antes de dónde aparece), grito que te empuja sin daño y lo deja aturdido 2 s, coraza de rayos 3 s (no se le puede dañar; rayos con aviso) y diablillos de 1 golpe; tras 3 golpes seguidos reacciona (no se le gana encadenando 15) y tras 5 muertes seguidas ataca algo más suave.
- **Experimentos de DEBUG (apagados)**: "Sangre ambiental" (manchas rojas en las esquinas que crecen con tus bajas, sin tapar el centro ni el HUD; con 3 invitados o menos caen gotas finas desde arriba) y "Mensaje cada 10 bajas" (cartelito de 1,5 s, ES/EN); banderas `-goretest N` y `-goretoast N`.
- **Ko-fi, tributo y periquito**: icono propio de taza (no el logo del servicio) abajo a la derecha del menú principal, con confirmación "¿Abrir la página del proyecto en el navegador?" (por defecto NO) que abre https://ko-fi.com/frange_tips con el navegador del sistema; línea "Este no es el mejor juego del mundo, es solo un tributo" centrada abajo; el periquito saluda (14 frases) cuando el cursor está encima; la mención al juego original sale del menú y queda solo en Créditos.
- **Trofeo "Pobre Keny"**: mata a Keny 15 veces en total (se acumula entre partidas y pantallas; el guardado antiguo sigue valiendo, empieza en 0). El aviso dice "Oh Dios mío, ¡ has matado a Keny !" y da una parka naranja; los trofeos pasan de 71 a 72 (70 cuentan para el total: los de 2 jugadores son opcionales).
- **Bazoka de la policía**: si 2 policías te persiguen y te ven esconderte, 1 de cada 10 veces uno apunta y vuela el escondite; sales despedido y tienes 2 s para escapar.
- **Asesinos especiales garantizados**: si pasan 2:30 de partida sin asesino y hay 8 o más invitados, aparece uno (prioriza los que faltan por desbloquear); a veces llega un 2º (~18 % de las partidas con asesino) y rarísimo un 3º (~4 %), siempre distintos, máximo 3 a la vez, respetando el tope de invitados y la cuota de policía; no en Infierno, Isla ni sigilo; bandera `-killers 2|3`. Deben matar entre 3 y 6 invitados antes de que la policía vaya a por ellos.
- **TOC, TOC en el WC portátil**: si llevas 25-40 s escondido en un WC portátil, un invitado con ganas llama y te saca para entrar él; sales aturdido 0,8 s, sin daño ni estrellas; no ocurre con la policía persiguiéndote.
- **Furgoneta negra y coche negro** (raros de calle): la furgoneta pasa a veces por la carretera y otras llega con el equipo de cuatro; el coche de luz roja deja a un invitado famoso en la puerta y se marcha. 5 personajes famosos nuevos (Michael Night, Hannibal Smoth, Facemon, B.A. Barakus, Murdack) más el Doctor Eggmon (álbum 326), cada uno con ficha. Bandera `-ateam car|van|pass`.
- **Oferta de Murrey (100 % + Isla Nublada)**: solo sale cuando lo tienes TODO (todas las fiestas, todos los trofeos que cuentan, todos los personajes, VIP, asesinos, policías y toda la tienda) y has ganado la Isla Nublada. Murrey te habla en 10 burbujas (felicitación, la fiesta que no es de este mundo, el secreto "One Pice / Big Whoap", el modo Dios o Debug) y pregunta ACEPTAR / CANCELAR. Murrey y su globo se colocan en la esquina inferior derecha de la habitación: no tapan el menú, el título ni el logo. Su icono se queda fijo en el menú (1 y 2 jugadores) y charla solo con frases variadas; al pulsarlo recuerda el código y ofrece "¿Volver al Infierno?".
- **Infierno**: caída con música metal procedural y Murrey de espectador con comentarios. Final gracioso de 30 s: el cofre "Big Whoap" que no era, el mando del modo DEBUG y una conga de diablillos con los trajes de Satán. Tras la conga y los trajes, Murrey muestra una pantalla "MODO DEBUG" con las flechas del código y la frase "Pulsa el código sólo en el menú principal..."; esa primera vez el DEBUG queda activado al volver al menú (rejugar el Infierno no repite nada).
- **Trajes de Satán**: dos trajes (rojo J1, morado J2) que se desbloquean al acabar el Infierno la primera vez; la tarjeta de trajes al final solo sale esa primera vez.
- **Código secreto de DEBUG**: ↑ ↑ ↓ ↓ ← → ← → en el menú principal abre DEBUG en cualquier partida, también nueva y sin progreso; Murrey lo enseña al vencer a Satán la primera vez.
- **Trofeos opcionales de 2 jugadores**: los dos trofeos que solo se consiguen con compañero (Equipo médico, Cómplice de fuga) y 6 nuevos (Pareja de baile, Choca esos cinco, Agente despistado, Médico de guardia, Ni un rasguño, Sin aliento) forman la sección OPCIONALES (marco verde azulado, contador propio "Opcionales 2J: x/y"). No cuentan para el contador (ahora 70 trofeos), el 100 %, el modo oro/plata, la celebración del último trofeo ni la oferta de Murrey; siguen dando aviso y premio y lo ya ganado en tu guardado se conserva.
- **Habitación y cama**: 8 posturas de dormir dibujadas, giros con fotogramas intermedios, entrada bajo la manta y despertar sentándose; ambientes por nivel del menú (noche lluviosa, ciudad de noche, amanecer, atardecer); cuadros, consola retro, alfombra, planta, periquito amaestrado con jaula y 14 gags; textos del durmiente reescritos.
- **Personajes**: nombres visibles de los tres niños cambiados (MuppetNotFound, PixelKing, KaiserJabali; el guardado no se toca); Beabis y Butt-Hed redibujados con un dueto nuevo.
- **Estación espacial**: la estación tiene 2 cámaras de seguridad y alijos propios (taquilla y contenedor espacial); los pies de texto de intro, llegadas e invitación respetan el margen del borde.
- **Textos editables**: carpeta `assets/text/` con 17 ficheros en español (invitados, famosos, vips, policía, fbi, power_rangers, asesinos, enemigos, duetos, locales, animaciones, murrey, infierno, dormitorio, eventos, prensa, nombres) y `LEEME_TEXTOS.txt`. El juego los lee al arrancar, con las frases de fábrica de respaldo, y avisa si una frase no cabe en su ventana.
- **Selector de pantallas**: miniatura de Isla Nublada y de ALEATORIO (un dado); todas las filas tienen imagen.
- **ESCENAS y DEBUG**: lista única numerada (14 filas; las 11 primeras coinciden con ESCENAS del menú, con caída al Infierno y nuevo Satán). DEBUG con las 21 animaciones por orden, reproducibles sin tocar la partida; pestaña MENÚ.
- **Récords**: un aviso con jingle al batir tu racha o tu mejor marcador de una fiesta; Murrey celebra el primer récord; el detalle del selector muestra la mejor puntuación y la racha (1 y 2 jugadores por separado); en la CARRERA hay 3 víctimas más para matar; tras el Infierno sale una tarjeta con los totales de tu carrera; el aviso del 100 % dura 4 s más.
- **Burlas de Murrey**: cada 3 muertes Murrey se burla a pantalla completa (más de 50 frases ES/EN, para 1 y 2 jugadores, algunas según cómo moriste); la pausa muestra el contador de muertes; si abandonas con Esc, Murrey se ríe.
- **Murrey del menú y el periquito**: Murrey comenta tu progreso, da pistas y te saluda tras días sin jugar, y se despide al salir (1,5 s como máximo); consejos de Murrey en las pantallas de viaje y en la llegada a la isla; el periquito habla y luce cosméticos de los 6 trofeos opcionales de 2 jugadores (sombrero de fiesta, gafas, antifaz, corbata, corona y sombrero de copa) y cruza la pantalla de victoria de vez en cuando; los invitados reaccionan cuando matas a Keny.

### Cambiado
- **El jefe DJ de BARCELONA ya es juego real** (fila 3 de la lista; solo en la campaña normal, no en aleatorio, RETO DE HOY ni SIGILO): la fiesta arranca con la cabina protegida y hay que vencer al DJ TRENCADÍS para completarla (la medalla y el progreso funcionan igual; una fiesta ya ganada conserva su estado y juega el jefe al entrar). Al saltar, la pista queda LIMPIA (sin mesas, sillas, barra, plantas ni coches; solo muros exteriores, plataforma y una valla que cierra la puerta) y no puede aparecer ningún invitado, guardia, policía ni estrella hasta que ganas. Si el jefe te mata solo se reinicia la pelea (no se recarga la fiesta ni vuelven invitados ni objetos); el afro crece solo con las muertes que causa el jefe. Ataques nuevos con aviso: abanico de discos con carril libre verde, altavoces que brillan y lanzan ondas, y láser giratorio con anillo seguro; como Satán, se teletransporta cada 4 golpes (marca de 0,6 s), queda protegido un instante tras cada golpe y al 3º seguido grita (empuja sin daño y se marea) o levanta un escudo de 1,8 s. Los ataques son ahora una tabla de funciones y los jefes una tabla `bossDefs` (Esquí, Tren y Estación Espacial solo necesitan añadir su fila). DEBUG > JEFES lanza peleas sueltas con la pista limpia.
- **JEFE FINAL: DJ SUPERNOVA en la ESTACIÓN ESPACIAL** (fila 25, la última antes de la isla; solo en la campaña normal, no en aleatorio, RETO DE HOY, SIGILO ni editor). Una consola flotante en el centro de la sala de mando, con anillos de escudo giratorios, protege al DJ (casco de astronauta con visera de neón, traje plateado con LEDs, capa de estela y dos luces orbitando) hasta que mueren todos los invitados; entonces salta y hay que vencerlo: 15 golpes (26 con 2 jugadores), 4 fases con canción propia (synthwave, trance espacial, techno industrial y "supernova" a 170 bpm; el tempo del juego no cambia). Ataques con aviso de 1,3 s o más y aturdimiento después: meteoritos (sombras redondas en el suelo), gravedad (te atrae al centro mientras gira un láser; el anillo verde es seguro), agujero negro que arrastra (siempre más lento que tú; el centro hace daño), clones (3 hologramas SIN sombra más el real; un golpe disipa a los falsos sin contar) y teletransporte que cae a tu espalda con anillo de aviso. Arena limpia al saltar, puertas de los muelles y módulos cerradas, sin invitados ni policía; la gravedad cero de la estación se apaga durante la pelea. Mismas reglas que el marco (protección tras golpes, teletransporte cada 4, escudo/grito, afro por muertes del jefe, Murrey cada 5 derrotas con pista); al ganar sigue el FINAL de siempre y después la isla.
- **JEFE DJ de la ESTACIÓN DE ESQUÍ: DJ VENTISCA** (fila 11; solo en la campaña normal, no en aleatorio, RETO DE HOY, SIGILO ni editor). Parka blanca con capucha de piel, gafas espejadas y barba con escarcha; su cabina es un chalet de madera con altavoces entre troncos y guirnalda de luces, sobre una plataforma de tablones en mitad de la nieve, protegida (escudo) hasta que mueren todos los invitados; entonces salta y hay que vencerlo: 10 golpes (17 con 2 jugadores), 3 fases con canción propia (eurodance de montaña, trance gélido y hardstyle; el tempo del juego no cambia). Ataques con aviso de 1 s o más y aturdimiento después: bolas de nieve que ruedan y crecen por carriles marcados con flechas (ninguno cae encima de ti), avalancha (el suelo se oscurece en columnas y cae la placa de nieve; quedan carriles libres), círculos de hielo que se cierran y dejan 9 s de hielo en el que resbalas como en una pista, muñecos de nieve de un golpe que no cuentan para ganar y eslalom por un raíl rojo que acaba en un banco de nieve (2 s mareado). Al saltar se quitan las vallas de la pista de hielo, queda la pista limpia (sin mesas, árboles ni muñecos, solo muros, plataforma y una red naranja que cierra la puerta) y no aparece nadie más. Murrey: "Cuando el suelo se oscurezca en columnas, sal de ellas".
- **JEFE DJ de la ESTACIÓN DE TREN: DJ EXPRESO** (fila 18; mismas reglas). Uniforme de revisor con botones de latón, gorra, bigote y silbato; su cabina es el puesto de megafonía del andén (bocinas, paneles de salidas y reloj) sobre una cubierta de acero en el centro del andén superior. 12 golpes (20 con 2 jugadores), 3 fases con canción propia (electro swing, drum and bass y breakbeat). Ataques con aviso: un tren que cruza las vías con bocina, luces y banda roja de 1,6 s (con un hueco entre vagones; los andenes son seguros; en la fase 3 dos trenes), maletas que vuelan en arco y caen en círculos rojos que se cierran, silbato con cono de vapor (hacia ti, con un lado y su espalda seguros marcados en verde), torno con barras que giran despacio (el centro junto a él y fuera de las puntas son seguros) y pasajeros dormilones de un golpe que no cuentan. Al saltar desaparecen las vallas de las vías y los trenes normales (solo corren los suyos), se cierran con barreras la puerta de la calle y las dos entradas del vestíbulo y queda la pista limpia. Murrey: "Si suena la bocina, sal de la vía".
- **Cadáveres fuera de la arena de los jefes**: al saltar el DJ (y al reiniciar la pelea) desaparecen los cadáveres y las manchas de sangre del suelo, en todos los jefes (también BARCELONA).
- **Textos legales reformulados**: el juego es totalmente gratis y no se pide dinero; las parodias son parodias sin vínculo con sus titulares; el enlace de Ko-fi es solo un enlace externo e independiente (LICENSE, LEEME, README, créditos del menú y del final, y una línea pequeña en la pregunta del Ko-fi); fuera las frases de "donación/apoyo".
- **Ko-fi, ahora "página del proyecto"**: el diálogo del menú pregunta "¿Abrir la página del proyecto en el navegador?", los textos legales ya no hablan de dinero y se retira `.github/FUNDING.yml` (sin botón "Sponsor" de GitHub).
- Textos legales: Créditos citan Go/Ebitengine (Apache-2.0), NOTICE y LICENSE (los créditos del final duran más para que se lean); NOTICE incluye la SIL OFL 1.1 de las fuentes; los gritos de los pilotos de F1 pasan a frases neutras; "Cazafantasmos" pasa a "Ghostbusterz" y "Hombre Araña de Cocina" a "Spaiderman de Cocina" (nombres con una letra cambiada).
- **Infierno**: los invitados actúan como guardias (te persiguen y atacan; máximo 3 a la vez, con aviso); su golpe te vuelve esqueleto la 1ª vez y te mata la 2ª. Satán tiene 25 de vida (barra de 25 segmentos) y 4 ataques con aviso en el suelo (zarpazo, embestida, abanico de fuego y lluvia de bolas de fuego); cara seria, ojos al frente.
- **Intro**: ya no muestra a los vecinos muertos ni la habitación dorada con la historia terminada (usa siempre el nivel normal).
- **Animaciones**: sin el "cri cri" (luciérnaga silenciosa); la ventana de "En casa" vuelve a mostrar la fiesta del vecino (muda). ESC sale de todas y ENTER pasa al siguiente paso; la tarjeta final con Murrey y el FIN se cierra a los 0,4 s; salir antes concede lo mismo que verla entera. Tiempos de lectura en todas, también en 2 jugadores, con relojes por escena.
- **Invitación**: empieza en la cabina de la estación espacial rehecha con solo piezas de estación (estrellas, la Tierra, astronautas, el sobre rebotando en gravedad cero); sin rótulo de buzón.
- **Selector de pantallas**: panel de información en una columna alineada a la izquierda con jerarquía (título, tipo de fiesta, medalla con su objetivo y pista).
- **Final secreto y foto de familia**: los tres niños dan vueltas y saludan a cámara.
- **Variedad de fiestas**: el espontáneo en calzoncillos solo en ~la mitad de las fiestas; en la Isla Nublada no salen sucesos raros, espontáneo ni animadoras; OVNI, fantasma y T-Rex más probables tras 6 fiestas sin verlos (no se guarda).
- **Personajes famosos**: conseguir uno exige 3 muertes de la misma cara (antes 5); fichas, pistas y contadores muestran n/3. Con muchos pendientes llegan hasta 8 famosos más por fiesta (sin pasar del tope de invitados).
- **Isla Nublada, T-Rex**: ya no atraviesa vallas, rocas ni props y recorre toda la isla; tiene mucha vida (barra al ser herido) y la policía le dispara si lo ve; con 0 de vida cae 30 s y se levanta con la vida completa; la cola también mata (aviso con anillo rojo).
- **Repositorio**: reorganizado (código en game/, scripts en scripts/, documentación en dev/); el juego no cambia.

### Arreglado
- **Infierno de 2 jugadores**: los dos tronos (Satán rojo y Satanasa rosa) quedan centrados en la sala, simétricos respecto al eje (a 52 px de cada lado), con sus llamas, jefes sentados, puntos de aparición y el final (cada jugador en su trono) ajustados; con 1 jugador Satán sigue en el centro. Test nuevo.
- **Periquito del menú**: el saludo al poner el cursor encima ya sale siempre. Antes la frase se descartaba en silencio en las perchas sin hueco libre encima (marco de arriba a la derecha y vitrina: 0 de 14 frases cabían) y se gastaban los 3 s de silencio; ahora la burbuja prueba arriba, abajo, izquierda y derecha. Además el cursor cuenta 10 px alrededor del dibujo y el saludo también sale mientras suena una escena de la habitación (salvo la del propio periquito). Tests nuevos (`budgie_hover_test.go`).
- **Castellano en la versión inglesa**: los textos cortos dentro de frases compuestas ("+50 LIMPIO", "+15 veneno", nombres y descripciones de la tienda con color, uniformes) ya salen en inglés (el traductor ahora entiende palabras sueltas completas); el inglés ya no lleva los signos ¡ y ¿; y se tradujeron el veneno, el pirómano, los bomberos, el T-Rex, los gritos de fuego y de F1, las intros de la Isla Nublada y del óvalo de Nashcar y todas las escenas de 2 jugadores (intro, interludios, finales). Test nuevo (`i18n_audit_test.go`) que impide que vuelva.
- **Invitación y finales**: el sobre de la estación espacial ya no vuela ni gira por la sala (queda quieto sobre la consola); en todas las escenas de meterse en la cama de los finales (cama con ovejas y "mientras, en casa", normal y secreto, 1 y 2 jugadores) los invitados de la ventana salen muertos, sin baile ni música, y el periquito vuela y acaba dormido en su jaula.
- Estación espacial: props propios de estación (sin muebles domésticos), suelos de panel y rejilla, mesas, sillas y cabina técnica de acero, y miniatura nueva en el selector.
- Rótulo del primer escenario subido para que se vea entero.
- Habitación: las nubes quedan dentro del cristal de la ventana, la intro usa la habitación nueva con el periquito (dibujado sobre la vitrina de trofeos), la estantería apoya en el suelo y el relieve de la manta se recorta a la cama.
- Habitación y cama: el durmiente de la cama es el propio sprite del skin (con cuernos, alas, capa...) y la sábana sigue su silueta; márgenes corregidos en la habitación (panel "COMPLETADO/Faltan", bocadillo 2P, vaso y reloj de la intro).
- Cola del WC portátil: quien se cuela ya llega caminando (camino de 260 px como máximo).
- Las Vegas "Grandes apostadores" y el rey cerdo del Skate Park ya no se quedan sin VIP o sin rey por el tope de invitados.
- El premio de un trofeo ya ganado (p. ej. el Rey Calavera de "Mina perfecta") se entrega al abrir el juego.
- Un asesino de trofeo pendiente puede aparecer y se gana matándolo, con pista en OBJETIVOS; los personajes con 3 o más muertes quedan conseguidos al arrancar.
- En el Infierno, el primer golpe de Satán convierte en esqueleto con cualquier skin; las bajas del Infierno no cuentan para trofeos ni estadísticas.
- DEBUG: la demo de Murrey y la sangre ya no hace bucle y la sangre cubre toda la pantalla.
- El globo de la calle ya no tapa "[E] Comprar (gratis)" del vendedor; los globos de la invitación de 2 jugadores salen centrados y con el mismo papel arriba y abajo; errata "todas las fiestas".

---

## [v1.9.0] - 2026-11-20 - medio

### Añadido
- **Oferta de Murrey y transición de sangre**: en el menú ORO, tras cerrar el aviso del DEBUG y unos segundos de calma, Murrey habla de una fiesta más "solo para valientes" (ACEPTAR / CANCELAR, teclado, mando y ratón). Aceptar guarda el desbloqueo del Infierno (campo nuevo opcional `hellUnlocked`, los guardados antiguos no cambian) y el menú se tiñe de rojo sangre con chorros y goteo hasta llenar la pantalla; entonces empieza EL INFIERNO. Cancelar no se repite hasta abrir el juego otra vez (menu_murray.go, menu_blood.go). DEBUG: fila "Murrey y el Infierno".
- **EL INFIERNO** (pantalla secreta final, después de la Isla Nublada; solo con 1 jugador): invitados nuevos (esqueletos, demonios, vampiros, súcubos, diablillos y la Muerte), tierra roja agrietada, ríos de lava, estacas con calaveras, antorchas, jaulas y pentagrama. Satán, grande, está sentado en su trono; al matar a todos se levanta y te persigue (aviso rojo en el suelo antes de cada golpe). 10 golpes lo derrotan; su primer golpe te convierte en ESQUELETO y el segundo te mata (la pantalla se reinicia). Al ganar te sientas en el trono y te conviertes en el nuevo Satán, fundido a negro, 3 s de espera y vuelta al menú ORO. No cuenta para trofeos, medallas ni los objetivos; aparece al final de la lista de fiestas una vez aceptada la oferta del menú ORO. DEBUG: ir al Infierno, hacer que Satán se levante, golpearle, efecto esqueleto y ver el final (fila "… y el Infierno", bandera `-hell N`) (hell*.go).
- **Menú**: junto al autor ahora pone el año, "Frange 2k26" (help.go).
- **Faltantes con prioridad muy alta**: los asesinos Calabaza, Bebé gigante y Doctor Pico no salían nunca con la carpeta assets (no tenían archivo y el juego solo sacaba los exportados); ahora salen. Los famosos que faltan (95 de 97 solo entraban como "visitantes") vienen 12 por fiesta (antes 4), primero los que ya llevan muertes (las 5 muertes del mismo personaje); peso de aparición 3 a 12 (killer.go, goalkillers.go, goalchars.go, famousprio.go). El Rey Calavera sigue siendo premio del trofeo "Mina perfecta".
- **Plaza de toros**: los invitados que huyen del toro por la puerta sur (y las demás) ya no se esfuman justo en la boca de la puerta; siguen caminando unos px por la explanada antes de irse (bullwild.go).
- **DEBUG reorganizado en 5 páginas** (REGLAS · PROGRESO · FIESTAS · MENÚ Y MURREY · INFIERNO, con pestañas; ↑ ↓ pasan de página al llegar al final, también Tab / RePág / AvPág y clic): filas propias para Ir al INFIERNO, Satán (levantarse, golpear +1, esqueleto, final del trono), Infierno desbloqueado, oferta de Murrey, transición de sangre, aviso ORO con el código secreto, celebración del último trofeo, estado del menú (Básico/Bronce/Plata/Oro) y "Faltan por conseguir" (personajes, VIPs, asesinos, policías). Las dos filas de puntos pasan a una. Todo sigue siendo solo de sesión (debugmode.go, menu_murray_debug.go, hell_debug.go).
- **DEBUG secreto recuperado**: ↑ ↑ ↓ ↓ ← → ← → en el menú principal (teclado o mando) abre la fila DEBUG en cualquier
  partida. Al llegar al modo ORO por primera vez sale un aviso de enhorabuena con la secuencia dibujada con flechas
  (una sola vez, tras el final y la celebración del último trofeo). Ya no depende de la Isla Nublada ni de vencer a Satán.
- **Menú**: el nombre del modo (Básico, Bronce, Plata, Oro) bajo la ventana, con el color del modo, en 1 y 2 jugadores.

### Arreglado
- **Trofeo Amigo de los poderosos**: la meta ahora es el menor entre 2 y los VIP que hay en la fiesta, así que se puede conseguir aunque solo haya un VIP.

---

## [v1.8.2] - 2026-11-19 - menor

### Añadido
- **Trofeos**: el contador de trofeos está siempre visible y se pone dorado al llegar a 71/71. Al conseguir el último
  trofeo hay una celebración con sombrero. Depuración: bandera `-alltrophiesdemo` para verla.
- **Menú por modo**: frases, colores, sábana y vitrina del menú cambian según el modo (bronce, plata u oro) en 1 y 2
  jugadores. Depuración: bandera `-menumode`.
- **Menú**: todo el menú sigue un único modo (letras, logo, vitrina, sábanas); plata = campaña + (todos los trofeos o toda la tienda); oro = todo al 100 %.
- **Famosos que faltan**: tienen más peso (3) al elegir quién llega a la fiesta; excepciones: Sam-sam, César, Diego y
  los niños. Los asesinos ya priorizaban a los que faltan.
- **Las Vegas**: el chip del objetivo muestra "extra n/3". La etiqueta dorada de la leyenda se explica en la ayuda.
- **Nota interna (solo desarrollo)**: el fichero `debug.flag` activa atajos de desarrollo; no se distribuye (build.sh y
  mkpatch lo excluyen de zips y parches).

### Cambiado
- **Nashcar**: la gente es más pequeña (escala 0,72); sin paraguas por ser demasiado grandes para ellos.
- **Trofeo Amigo de los poderosos**: ahora se consigue bailando con un VIP dentro de su zona.
- **Las Vegas**: texto del objetivo aclarado.

### Arreglado
- **Invitados atascados**: un vigilante de caminata (`walkWatchdog`) los libera y los invitados parados ya no se
  teletransportan (`settleIdleGuest`).
- **Tiempo**: se congela al morir o ser capturado.
- **Pruebas**: `TestTestsRestoreLanguage` (idioma restaurado en la prueba de la celebración) y la prueba del paraguas,
  que ahora comprueba que la gente pequeña no lleva paraguas.

---

## [v1.8.1] - 2026-11-18 - menor

### Arreglado
- **Estrellas y policía (5.ª vez reportado)**: el nivel máximo de estrellas alcanzado en la partida es ahora un suelo
  PERMANENTE hasta cargar otra pantalla. Antes, al cerrarse un caso (captura, disfraz) se olvidaba el suelo y la
  unidad, y la siguiente llamada volvía a empezar con la policía local aunque ya hubieran venido los Power Rangers.
  Ahora cualquier llamada nueva envía directamente la unidad del suelo (Rangers si se llegó a 5), las estrellas del HUD
  nunca bajan (también se ven mientras no hay unidad en escena) y solo pueden seguir subiendo.

### Cambiado
- **2 jugadores, la policía**: si cae el segundo jugador mientras el primero está atado esperando ayuda (o con las
  ganzúas ya puestas), la partida YA NO se acaba al instante. El primero recibe unas ganzúas de emergencia: su
  temporizador de 20 s aparece sobre él, las cadenas se rompen solas al terminar y sale con el traje de preso. Si se
  libera, puede rescatar al segundo con una pulsación de E. Si el que se liberó vuelve a ser capturado antes de rescatar
  al otro, o si el primero ya había gastado su oportunidad, pierden los dos. Mensajes nuevos en español e inglés.

### Añadido
- **Periódico del final de la fiesta**: si al terminar hay un jugador capturado o muerto, la portada lleva un sello de
  goma rojo, inclinado y de borde doble, estampado con un golpe: CAZADO (BUSTED) si lo atrapó la policía o MUERTO (DEAD)
  si murió (si hay de las dos, MUERTO; con dos jugadores cuenta cualquiera de los dos). No tapa el titular ni la foto y
  no aparece en una victoria normal.
- **Depuración**: bandera `-paperstamp 1|2` (con `-leveldonedemo`) para ver el sello de CAZADO / MUERTO.

---

## [v1.8.0] - 2026-11-18 - medio

### Añadido
- **El juego pasa a llamarse PARTY ROCK!**: logo nuevo (amarillo, rojo y morado), icono nuevo, ejecutables `PartyRock` y
  `PartyRockEditor` y zips `PartyRock-*`. Tu partida y tus ajustes se conservan. Al aplicar el parche hay que borrar los
  `PartyHardy*` antiguos (ya no hacen falta).
- **Trofeos**: más gatos por encontrar, trofeos Veterano (25) e Imbatible (26) con escenarios distintos, pistas en los
  trofeos secretos, "Bañado en oro" sin spoiler y un aviso lateral al ganar uno dentro de la pantalla de trofeos.
- **BARCO**: fondo fijo y fauna marina (peces, delfines, focas y tiburones) sin repetir animales.
- **DEBUG**: premio al completar la Isla Nublada (en esa partida el modo DEBUG está siempre activo) y menú DEBUG
  actualizado.
- **Marca de fiesta completada** por fila en el selector; las estadísticas van ligadas al selector.
- **2 jugadores**: la cabina amarilla cura una vez por jugador, con pantalla de 60 s y reloj visible; el atado por la
  policía solo escapa si su compañero le da las ganzúas (20 s); si lo recapturan, queda como disparo sin resurrección;
  trofeos de ayuda entre compañeros.
- **Interludio del cohete rehecho**: billete de 1987, sello, loopings y llegada a la estación.
- **CRUCERO NOCTURNO**: mar abierto alrededor del barco (puesta de sol, nubes, gaviotas, faro que parpadea, velero, brillo
  del sol, estela y espuma, boyas con luz y guirnaldas en la cubierta) sin mover la cámara.
- **BANCO, detectores de metales**: todos los arcos pitan cuando pasan J1 y J2 (también el de la puerta interior de la
  cámara), y un guardia o un policía acude a mirar; si se repite, se llama a la policía (sin esposas).
- **Trofeos secretos con pista**: debajo de "???" aparece una pista vaga; con 10 victorias o más pasa a ser una pista
  concreta.
- **PLAZA DE TOROS**: el toro salvaje empieza dentro del ruedo, sin caballo, con la vista limitada, y embiste también a
  los policías.
- **CIRCUITO DE NASHCAR**: la calle normal (acera, asfalto y línea discontinua) ocupa el sitio de la grada inferior, por
  donde van la policía y las ambulancias; las gradas de arriba están animadas (flashes de cámara y la ola); de vez en
  cuando algunos invitados cruzan por el paso de cebra, con balizas y riesgo de atropello; las personas miden 0,9 y los
  vehículos de la calle 0,45; los coches de carreras van más lentos y todos en un solo sentido.

### Arreglado
- **Invitados dentro de paredes o muebles**: al generar la fiesta y mientras caminan o esperan, nunca se quedan dentro de
  una celda sólida (se recolocan en el punto libre más cercano).
- **2 jugadores**: un jugador ya no puede golpear a su compañero (el herido ya no aparecía duplicado); morir con tu propia
  trampa (explosión, cohete, gas) te deja herido y revivible, y el compañero inocente ya no recibe las esposas; la policía
  no se va mientras alguien sigue detenido, y el aviso de "ya gastó su ambulancia" ya no sale al intentar liberarle.

### Cambiado
- **Trofeo "Exterminador" (15 asesinos especiales) retirado**: el trofeo ya no existe (quedan 71) y su premio, el asesino
  El Rey Calavera, se consigue ahora con el trofeo secreto "Mina perfecta" (3 muertes con una sola trampa).
  "Matamonstruos" sigue dando la Guadaña. Los guardados con el trofeo antiguo siguen cargando.
- El **traje de inmunidad** bloquea toda muerte.
- **Zombis dispersos** por el mapa en lugar de agrupados.
- Las **estrellas de policía y la unidad de policía** siempre coinciden; solo una captura (caso cerrado) lo reinicia:
  si escapas, la siguiente llamada envía directamente la unidad ya alcanzada (militares otra vez, sin repetir la escalera).
- **2 jugadores**: una sola pulsación de E entrega las ganzúas (ya no hay que mantenerla); el compañero esposado lleva
  el traje de preso desde que lo atrapan (J1 rayas blanco y negro, J2 al revés); la bola y cadena ya no suena; el cartel
  de "compañero herido" es más pequeño, semitransparente y se aparta si un jugador queda debajo.
- **Objetivos más asequibles** (21 de 25 fiestas): casa 5 a 3, París 8 a 5, Miami socorristas 5 a 8 primeras bajas,
  Rancho 4 a 3, Alcalá 5 a 3, Crucero visto 2 a 3, Estadio 8 a 5, Guadalajara DJ entre los 3 últimos, Circuito 6:00 a
  8:00, Esquí 4 a 3, Azotea 5 a 3, Autopista hasta 2 estrellas, Italia 6 a 4, Tren 4 a 3, Oktoberfezt 6 a 4, Disco 8 a 5,
  Pirata 5 a 3, Estación espacial 5 a 3 y Las Vegas hasta 3 bajas extra.
- **Estrellas de policía**: el suelo de estrellas se mantiene por caso (nunca baja dentro del mismo caso) y una unidad
  más lenta que llega después de otra superior no rebaja el caso.
- **Halos** de policías, guardias y asesinos más altos e intensos.
- La **barra de correr** se recupera el doble escondido.
- **Vestuario**: el uniforme de Rangers respeta el color elegido.
- **Asesinos**: aparecen con probabilidad 0,85 por fiesta (unas 1,5 veces más) y se desbloquean también si los esposa la
  policía o los aplasta un vehículo.

## [v1.7.0] - 2026-11-17 - medio

### Añadido
- **ESTACIÓN ESPACIAL con aliens**: muchos invitados alienígenas de formas y colores variados.
- **BARCO PIRATA** convertido en galeón (forma y fondo distintos del crucero) con kraken, ruleta y loro.
- **Música temática**: 3 canciones distintas por fiesta según su temática.
- **Idiomas locales**: en París algunos invitados hablan francés, en Italia italiano y en los sitios de España español
  (cuando el juego no está en español).
- **Animales atropellables**: coches y trenes también se llevan por delante a los animales.

### Cambiado
- **Nuevo orden de la campaña (25 fiestas)**: 1 Fiesta en casa, 2 Crucero nocturno, 3 Barcelona, 4 Estadio, 5 Circuito
  de Nashcar, 6 Miami Beach, 7 Guadalajara, 8 Plaza de toros, 9 Banco, 10 Las Vegas, 11 Estación de esquí, 12 Alcalá,
  13 Autopista, 14 Italia, 15 Skate park, 16 Pista de hockey, 17 París, 18 Estación de tren, 19 Oktoberfezt, 20 Fiesta
  en la azotea, 21 Barco pirata, 22 Cementerio, 23 Disco setentera, 24 Comisaría, 25 Estación espacial (y la isla
  secreta). Se **retira el PARQUE DE ATRACCIONES**: sus victorias y medalla guardadas se conservan; la partida guardada
  se adapta sola al nuevo orden (las fiestas que ya tenías abiertas siguen abiertas).
- **MIAMI BEACH** rehecha: azotea con piscina, DJ entre palmeras y Ocean Drive art déco con neones.
- **LAS VEGAS**: menos luz (fuente y tragaperras), carteles más pequeños que no tapan el mapa y tragaperras animadas.
- **Mensajes de eventos** en una sola barra abajo del todo (zona de la carretera), con prioridad para el objetivo al
  empezar; si pasas por ahí no te tapa.
- **Zonas VIP**: si un guardia te pilla fuera, te tira al suelo donde estés; si estás dentro, te arrastra y te tira
  fuera de la entrada (ya no te teletransporta).
- **COMISARÍA**: nadie llama por teléfono (sin cabinas), solo avisan los polis que te ven; se les puede matar y un
  mensaje al empezar lo explica.
- **PLAZA DE TOROS**: el objetivo es no matar a nadie con el cuchillo (trampas y veneno valen) y ya no tiene límite de
  tiempo.
- **Policías**: al llegar un tipo nuevo, los anteriores dejan de buscarte y se van.
- **Ponches** más visibles: 2 por fiesta, bien separados y uno cerca del DJ. Cabinas, armarios y demás guardan una
  distancia mínima entre sí.
- **Selector de fiestas**: título y descripción con letras más grandes.
- Brillo general de las luces de los niveles reducido.

### Arreglado
- **BANCO**: el rótulo dice BANCO, detectores de metales en las dos puertas de la caja fuerte, coger el oro da puntos
  pero los guardias van a por ti, la gente repartida por todo el banco y el reloj marca la hora real.
- El disfraz (traje de policía) ahora sí quita las esposas y cambia el aspecto.
- Pruebas automáticas al día con el nuevo orden y la fiesta retirada.

### Nota (depuración)
- La bandera `-level N` va por el índice interno de la fiesta (el de las partidas guardadas, 1 a 28), NO por la fila de
  la lista: 7 Alcalá, 16 Guadalajara, 27 Barco pirata, 28 Estación espacial; 9 (Parque de atracciones), 10 y 15 son
  fiestas retiradas.

## [v1.6.1] - 2026-11-17 - menor

### Añadido
- **Periódicos por fiesta**: cada fiesta tiene su portada, sus noticias propias y su foto del día en el periódico del
  final de la noche.
- **Globos de detalle en el HUD**: al pulsar los chips RETO y OBJ (o con la tecla Q) se abre un globo que explica el reto
  y el objetivo de la fiesta.
- **Mini iconos en todas las filas** del selector de fiestas.

### Cambiado
- **PLAZA DE TOROS** rehecha: 4 salidas, gradas sólidas, la zona VIP en la explanada y miniatura nueva.
- **LAS VEGAS** rehecha: la pista de baile en pleno bulevar, con atasco de taxis y limusinas, carteles de neón y
  decorados nuevos. Ya no lleva bola de espejos (está al aire libre y tapaba al DJ).
- **ESTACIÓN DE TREN**: los trenes pasan mucho más a menudo.
- **Álbum**: Personajes, VIPs, Asesinos y Policías en rejilla de 7 por fila, como los trofeos.

### Arreglado
- **Atropellos**: el golpe usa el dibujo real del vehículo y atropella a todos (también a los Pawer Rangers, a los
  policías...).
- El tirón (parón de un momento) al reiniciar una fiesta.
- En el BANCO, un VIP de la caja fuerte muerto por un coche, un tren o un asesino ya no te da su bonus ni su cromo (la
  medalla sigue contando a los VIP caídos por cualquiera).
- LAS VEGAS: una silla podía aparecer encima del punto de salida del jugador (ahora nada se coloca ahí) y la esquina
  de la capilla cerraba su puerta derecha.
- Pruebas automáticas al día (idioma restaurado tras los tests de iconos, cohete probado en solitario, textos de la isla
  sin nombres de la película).

## [v1.6.0] - 2026-11-16 - medio

### Añadido
- **CIRCUITO DE NASHCAR**: el circuito pasa a ser un óvalo (pista en anillo con meta a cuadros, gradas con público,
  boxes y pit lane; la fiesta es en el césped interior). Coches de carreras sin parar en 4 carriles (2 por sentido), a
  distinta velocidad, que atropellan; cada coche se ve en 8 direcciones y hay 8 decoraciones (llamas, cuadros, franja,
  calavera, rayos, estrella...). El giro de la afición usa la meta nueva.
- **BANCO** (nivel 3, en lugar del GLOW NEON): fachada de mármol con columnas y reloj, arcos detectores en la entrada, la
  sala de seguridad y la caja fuerte, ventanillas, cajeros, oficinas, sala de espera con pista, monitores de cámaras y
  una cámara acorazada vigilada por siete rondas de guardias. Medalla: "Elimina a los 2 VIP de la caja fuerte". Música
  jazz. Las victorias guardadas del nivel 3 se mantienen.
- **OKTOBERFEZT** (fiesta 22, en lugar de la FIESTA DE CUMPLEAÑOS): carpa bávara con banda de tuba y bombo, barras con
  barriles, mesas largas (a veces alguien se sube a bailar), banderines, noria y puestos; invitados y famosos vestidos de
  bávaros, música polka, 34 noticias propias. Medalla "Última ronda": 6 bajas de invitados que estén bebiendo. Se
  conservan victorias y medalla del cumpleaños.
- **Pistas de baile variadas**: 10 estilos que se mueven al ritmo (ola, ecualizador, ondas, vinilo, corazones y
  estrellas, flechas, bola de espejos, ajedrez, neón líquido y madera con focos); cada fiesta tiene el suyo y a veces
  usa otro. La disco setentera mantiene su suelo.
- **Selector de fiestas con miniatura**: la fiesta elegida se ve en una imagen de 320x180 con su título, descripción,
  medalla y objetivo; debajo, la lista compacta. Las fiestas no alcanzadas siguen ocultas (caja gris con candado).
- **Trofeos con icono propio**: cada uno de los 71 trofeos tiene su dibujo pixel art relacionado con su título; las
  series llevan marco bronce/plata/oro/diamante. Bloqueados en silueta con candado; secretos con "?".

### Cambiado
- **LAS VEGAS** en lugar del CASINO (mismo nivel y guardado): cartel de neón con bombillas, fuentes animadas, hoteles
  dorados con ventanas que se encienden, torre y globo; mesas redondas y tragaperras doradas con 777.
- **CEMENTERIO** con más decoración (ángel de piedra, altar con velas, ataúd, espantapájaros, postes de entrada, huesos)
  y 3 lápidas nuevas. **SKATE PARK** con raíl de acero y half-pipe redibujados. Zombis de un verde más vivo.
- El pogo y el pintor de fachadas también salen en la COMISARÍA; el pogo ya no en el nivel 3 (ahora el banco, jazz) y la
  ola ya no en el óvalo (sus gradas son parte del dibujo).

### Arreglado
- Las ventanas de los hoteles de Las Vegas cambian de verdad en cada fotograma.
- Un objeto colocado automáticamente (una silla) podía tapar la entrada de la zona VIP del cementerio.
- Tus mp3 terminados en "_polka" se reconocen como polka (solo suenan en el OKTOBERFEZT).
- En el BANCO el objetivo de BAJAS podía empezar sin hueco para los que llegan después (muchos famosos y 7 guardias).
- Pruebas automáticas al día con los niveles nuevos (atardecer del óvalo medido sobre su dibujo real, paredes de
  grafiti, pogo) y herramienta de miniaturas que ya no copia los ajustes del jugador.

## [v1.5.0] - 2026-11-15 - medio

### Añadido
- **Una sola MEDALLA por fiesta, con su OBJETIVO propio**: se gana venciendo la fiesta y cumpliendo su objetivo; los
  puntos ya no dan bronce, plata ni oro. El objetivo se ve en la lista de fiestas (medalla gris o dorada), en la placa
  de inicio, en el HUD ("OBJ 1/5", "OBJ OK", "OBJ FALLADO" junto al RETO) y en el periódico ("Objetivo cumplido"), con
  aviso al cumplirlo o fallarlo y una pista tras 3 intentos. Objetivos: HOUSE PARTY (esconde 5 cuerpos), MIAMI BEACH
  (los 3 socorristas en tus 5 primeras bajas), GLOW NEON (6 bajas durante los apagones), BARCELONA (envenena a 4),
  PLAZA DE TOROS (no mates: que lo haga el toro), PARÍS (8 bajas limpias), ALCALÁ (5 bajas en las terrazas), CRUCERO
  (que te vean matar 2 veces como mucho), PARQUE DE ATRACCIONES (caza a los 6 animalitos de la granja nueva), ESTADIO
  (8 primeras bajas en el césped), COMISARÍA (un agente de cada cuerpo), SKATE PARK (tumba 2 veces a Tecnoblade),
  CEMENTERIO (acaba con los 5 asesinos), GUADALAJARA (el DJ del templete, el último), CIRCUITO (gana antes de 6:00),
  ESQUÍ (atrapa a 4 con la bola de nieve), ROOFTOP (electrocuta a 5 en la piscina), CASINO (los 5 VIP antes que nadie),
  AUTOPISTA (nunca pases de 1 estrella), ITALIA (6 bajas en el anfiteatro), ESTACIÓN DE TREN (4 cuerpos en las vías),
  CUMPLEAÑOS (4 bajas con la tarta explosiva), PISTA DE HOCKEY (todo a mano), DISCO SETENTERA (mata a 8 mientras
  bailan), BARCO PIRATA (5 bajas a cañonazos) y ESTACIÓN ESPACIAL (5 bajas en gravedad cero). En la fiesta con medalla
  lo que pide el objetivo está siempre (tarta, cañones, cuadro eléctrico y gravedad cero que se recargan, 4 apagones
  en el Glow Neon, 5 VIP coronados en el casino, 5 asesinos en el cementerio...).
- **COMISARÍA** (nueva fiesta, en el sitio del FESTIVAL): la jubilación del comisario en el patio de una comisaría de
  ladrillo, con barra, pista con DJ, aseos, coches patrulla de los 5 cuerpos, garita con barrera y 10 agentes de
  plantilla que solo actúan si te ven matar o cargar un cuerpo. El FESTIVAL deja la campaña y el modo aleatorio.
- **TORO SALVAJE en la PLAZA DE TOROS**: sale de los toriles y embiste a los invitados (sus muertes cuentan en BAJAS pero
  no son tuyas); a ti te voltea la primera vez y te mata la segunda. Quien ve una cornada huye por las 4 puertas y se
  puede ganar sin matar.
- **Giros por nivel** (algunas fiestas): MAREA en la playa (la orilla se cubre y el mar se lleva los cuerpos), OLEAJE en
  el barco pirata y el crucero (todo se tambalea y resbala), GRAVEDAD CERO en la estación espacial, HIELO de verdad en
  el esquí y el hockey, NIEBLA en el cementerio (solo ves un círculo; los demás, zombis incluidos, tampoco ven),
  CAMPANAS en París, Alcalá y Guadalajara (el pueblo se para a mirar la torre), FICHAS en el casino (premio o ruina),
  AFICIÓN en el estadio y el circuito (gol o meta: celebran y ven menos) y COLAS en las atracciones del parque y el
  skate park.
- **Duelos de baile a muerte** entre invitados normales (~1 de cada 4-5 fiestas): reto, corro que aplaude, 2-3 rondas,
  votación y el perdedor cae (no es baja tuya); con noticia en el periódico.
- **Tecnoblade**, nuevo invitado famoso (el rey cerdo con corona, capa y espada, con sus frases): sale a veces entre los
  famosos; su tarjeta está en OBJETIVOS > PERSONAJES y, tras eliminarlo 5 veces, se viste desde el vestuario.

### Cambiado
- **Partidas guardadas**: se conserva todo; cualquier medalla vieja (bronce, plata u oro) pasa a ser la medalla nueva de
  esa fiesta, y las victorias y medallas del FESTIVAL pasan a la COMISARÍA. El trofeo "Bañado en oro" pide la medalla de
  todas las fiestas (las retiradas no cuentan).
- **Tope de 70 invitados** (95 con 2 jugadores) en cualquier fiesta y con cualquier llegada; las fiestas grandes (parque,
  esquí) bajan de 95 a 70.
- **Guardias con rutas variables**: cada partida barajan sus puntos, empiezan en otro sitio, añaden 2-4 puntos nuevos y a
  veces se escapan un momento a la barra, el baño o la pista.
- **Conga, pogo y la mano de Dios ahora salen**: la conga forma filas de 6 a 12 y se deshace sola; el pogo sale más
  (también en el estadio); la mano del demonio (~1 de cada 3-4 fiestas) y la de Dios (~1 de cada 9-10) tienen dados
  propios y la de Dios nunca pasa del tope de invitados.
- La barra de sprint va sobre el personaje: pequeña, sobre la cabeza de cada jugador (verde, amarilla o roja según lo
  que quede), solo mientras corre o se recupera y 1,5 s después de llenarse; ya no ocupa sitio bajo el marcador.
- Los asesinos especiales salen más (≈1 de cada 3-4 fiestas) y antes; Diego, César y Sam-sam ya no salen siempre ni
  siempre por el mismo lado; el traje dorado se ve aunque lleves otra skin.
- Ya en la v1.4.1 y siguen en esta: RETO cada 2-3 partidas y HUD pequeño, hora del día al aire libre, invitado secreto,
  personalidades, invitado con mal día, visitantes y cumpleaños, frases sobre el último suceso y rivalidad entre
  famosos, mandos genéricos en macOS, muebles, barras, helicópteros y plaza de toros redibujados, y fiestas sin abrir
  ocultas ("???") en el selector.

### Arreglado
- Tras escapar de la policía, la siguiente llamada vuelve a empezar por los policías normales y escala de nuevo (antes
  venía directamente el último cuerpo que hubo y las estrellas volvían al máximo alcanzado).
- Los eventos de fiesta casi nunca arrancaban (los invitados que acababan de charlar seguían "ocupados").
- La mano de Dios apartaba plazas del tope de invitados y casi nunca podía bajar; ahora baja pronto y solo crea los
  invitados que caben.
- Las alertas y los sitios de las muertes (alertPos/killPos) y la memoria de frases no se limpiaban entre fiestas.
- En el BARCO PIRATA un guardia podía empezar junto a la salida del jugador.
- El niño de la calle podía huir atravesando edificios.
- Dos guardias que se cruzaban de frente podían quedarse empujándose para siempre.
- MIAMI BEACH: una distribución dejaba sin sitio al toro mecánico.

## [v1.4.1] - 2026-11-15 - menor

### Añadido
- **RETO cada 2 o 3 partidas** (sustituye al RETO DE HOY, que desaparece de la lista de fiestas): al empezar sale una
  tarjeta corta con el reto y sus puntos, y en el marcador una ficha discreta ("RETO 1/3", "RETO 1:23", "RETO OK" en
  verde o "RETO FALLADO" en rojo). 12 retos distintos (no matar en 2 minutos, que nadie te vea matar, sin cuchillo,
  acabar antes de 4:00, que nadie llame a la policía, no correr, sin esposas, no pasar de 2 estrellas, cadena de 5,
  esconder 3 cuerpos, 3 bajas con trampas, 5 bajas limpias), de 300 a 700 puntos según la dificultad, que se suman al
  ganar la fiesta y salen en el periódico ("Reto cumplido"). Nunca el mismo dos veces seguidas; si pierdes, el reto te
  espera en la partida siguiente. En la lista de fiestas, donde estaba el botón, se ve cuándo llega el próximo.
  Partidas guardadas: nada se borra; el trofeo secreto del reto diario ahora se consigue completando un RETO.
- **El periódico cuenta TU fiesta**: cada una de las 26 fiestas tiene 30 noticias propias (en español e inglés) y el
  periódico de final de fiesta imprime tres: hasta dos sobre lo que pasó de verdad en esa partida (quién murió y cómo
  —cuchillo, veneno, trampa, explosión, descarga, fuego, atropello, animal, otro asesino, seguridad—, los famosos que
  estaban, el VIP, la policía) y una sobre el sitio (la noria, el telesilla, las cigüeñas, el loro del barco...). Nunca
  se inventa una muerte: sin datos salen noticias del lugar. No se repiten de una partida a la siguiente en la misma
  sesión. Nada nuevo se guarda en la partida.
- **Invitado secreto**: en una de cada tres fiestas de la campaña (más o menos), un invitado normal (nunca un VIP, un
  artista, un famoso ni un niño), distinto cada vez, lleva una estrellita dorada sobre la cabeza. Al empezar sale una
  línea corta ("Hoy hay un invitado secreto"); si lo eliminas tú, un aviso te lo confirma y al ganar la fiesta suma
  +300 puntos ("Invitado secreto" en el cuadro de puntuación y una noticia en el periódico). Cuenta como una baja más
  (ni doble ni extra de policía); si lo mata otro o se va, se pierde. No se guarda nada en la partida.
- **Premios de la noche en el periódico**: al completar la fiesta puede salir quién bebió más copas, quién bailó más
  minutos o quién fue el último en irse, con su nombre (solo invitados que ya tenían nombre; sin datos no sale). Ocupa
  el sitio de una noticia del lugar, así que siguen siendo tres noticias de la fiesta.
- **Escenas en la carretera** (como las obras: dados propios, solo en las fiestas con calle, una a la vez y como mucho
  dos por partida; no cuentan como sucesos de la fiesta): una grúa se lleva un coche mal aparcado con el dueño
  corriendo detrás, un camión de mudanzas pierde el sofá y lo suben entre dos, la barredora municipal recoge hojas y
  vasos, un repartidor de pizza se cae y la pizza acaba en manos de un invitado o de un perro, el coche de autoescuela
  avanza a tirones y se cala, el coche de boda con latas y pitidos, el camión de los helados (a veces se acaba), una
  pata con sus patitos cruza y el tráfico espera (nadie los atropella y no dan nada), un pelotón de ciclistas con uno
  en monociclo, un radar con flash y un conductor que saluda, y una limusina que deja a un famoso en una alfombra roja
  muy corta. Los coches de las escenas hacen cola como los demás y los de detrás esperan cuando paran.
- **Escenas en la acera** (comparten los dados y el límite de las escenas de la carretera): a una señora se le rompe
  la bolsa de la compra y la fruta rueda por la acera (la que llega a la carretera la aplastan los coches), un niño
  con una cometa que se engancha en un árbol o una farola, un hombre anuncio ("COMPRO ORO") que se marca una
  coreografía cuando pasa cerca de la música, un paseador con ocho perros que tiran cada uno por su lado y lo
  arrastran, un skater que intenta un truco, falla y se estrella contra un cono (se levanta y se va cojeando; si te
  acercas sale huyendo), un camión que pinta la raya de la carretera y quien la pisa deja huellas de colores un rato,
  un acordeonista en una esquina que se calla cuando pasa un policía y sigue cuando se va, y un cartero que reparte
  cartas hasta que le persigue un perro. Se puede matar a todos (menos al skater) y a los perros, como al perro
  callejero; solo salen si la acera está libre de punta a punta.
- **Visitantes sorpresa**: a veces (1 de cada 7 fiestas, más o menos) entra por el borde del nivel un grupo con
  comportamiento propio: un equipo de baile en chándal a juego que hace una coreografía sincronizada en la pista y
  luego se queda bailando, una boda (arroz, tres fotos con flash y la novia lanza el ramo: corren a por él varias
  invitadas), una excursión de turistas que sigue el paraguas del guía y hace fotos en cada parada, y una celebridad
  sin nombre con guardaespaldas rodeada de fans que piden autógrafos. Son invitados normales: cuentan para BAJAS x/N
  como los que trae una limusina (solo vienen si cabe gente), se pueden matar, ven y avisan como todos y se quedan en
  la fiesta. Si matas al que va delante o llega la policía, el número se corta.
- **Cumpleaños inesperado**: de vez en cuando un invitado cumple años: aparece una tarta pequeña con su vela (y a
  veces un globo), los vecinos se acercan y le cantan "¡Cumpleaños feliz!", sopla y aplauden. Si lo matas, hay
  pánico o llega la policía, se corta y se recoge. El periódico lo cuenta con su nombre (solo si pasó).
- **Hora del día**: las fiestas al aire libre (Barcelona, Plaza de Toros, Alcalá, Parque de Atracciones,
  Estadio, Festival, Skate Park, Guadalajara, Circuito, Esquí, Autopista e Italia) pueden tocarte de día, al atardecer
  (tinte anaranjado suave) o de noche (azul oscuro con farolas, cabina del DJ y pista iluminadas): la mitad de las
  partidas conservan su hora de siempre. Nunca tan oscuro como para no jugar (el mismo límite que las noches de
  siempre). Los interiores, las noches pintadas en el decorado (playa, neones, azotea, París, crucero, cementerio), el barco
  pirata, la estación espacial y la isla no cambian, ni el sigilo ni el reto. Solo cambia el dibujo: la vista de
  invitados, guardias y cámaras es la misma; el guardia con linterna solo sale de noche y el amanecer solo llega a una
  fiesta de noche. Nada se guarda.
- **Estilo de música de cada fiesta**: algunas partidas (dados propios, algo menos de la mitad) cambian el género de
  siempre por uno afín (la casa puede sonar a electrónica, disco o pop; la autopista a punk o metal; el casino a disco o
  clásica...). Cambia la música sintetizada (tres canciones del estilo: el DJ sigue cambiando de canción dentro de él),
  los bailes de la pista, la energía (se baila un 15-25 % más rápido o más lento y va más o menos gente a la pista) y
  una luz suave del color del estilo sobre la pista. La tarjeta del principio dice el género que suena. No cambian la
  música tras matar al DJ, los grupos con estilo propio, los menús ni las escenas, ni las fiestas de música fija (plaza
  de toros, cementerio, estación de tren, disco setentera, barco pirata, estación espacial, la isla) ni el sigilo.
  Nada se guarda.
- **Personalidades**: más o menos 1 de cada 5 invitados normales lleva un iconito sobre la cabeza con su manera de ser.
  TÍMIDO (gota azul): se aparta de los corrillos, casi no baila y sale corriendo si matas cerca. BAILARÍN (bola de discoteca): va
  más a la pista y baila más rato. GLOTÓN (muslito): va más a la barra y a la comida. CHIVATO (ojo): ve los cuerpos y
  las muertes desde más lejos, avisa antes y, si hay varios testigos, es él quien corre al teléfono. Son invitados
  normales (cuentan en BAJAS y se pueden eliminar); nunca artistas, VIP, famosos, niños ni el invitado secreto. No son
  sucesos de la fiesta. Nada se guarda.
- **Invitado con mal día**: en más o menos 1 de cada 4-5 fiestas de la campaña llega un invitado con una nube gris
  sobre la cabeza (borracho, ex o plasta, con su frase al aparecer) que persigue a los demás para darles la lata:
  unos se van, otros le aguantan y alguno le suelta una torta. Si lo eliminas tú (cuchillo, trampa...), +200 puntos
  al ganar la fiesta ("Invitado con mal día" en la puntuación y, si hay sitio, una noticia con su nombre); si no lo
  tocas, no pasa nada. Nunca es el invitado secreto. Nada se guarda.
- **Los invitados comentan lo que acaba de pasar**: a veces uno o dos invitados tranquilos que están cerca sueltan una
  frase corta en su bocadillo sobre lo último que ha ocurrido: una explosión (tarta, trampa, fuegos, coche, granada de
  humo), el apagón, la llegada de la policía, la ambulancia o los bomberos, un cuerpo ("¿Ese está durmiendo?"), un
  fuego, un famoso que llega, una conga, un pogo, una boda o un equipo de baile, y la tormenta (6-8 frases por suceso,
  en español e inglés). Como mucho dos bocadillos por suceso y cada invitado una vez cada 20 s; nunca tapan a los
  jugadores ni a otros bocadillos, y nunca hablan artistas, niños ni quien está en un suceso. No son sucesos de la fiesta.
- **Rivalidad entre famosos**: si coinciden en la fiesta Cristiano Ronalda y Lionel Mesi, Kylian Mbapé y Lamine Yamel,
  el rey del rock y el del pop, el fontanero y el erizo, o los dos Sayan, a veces (como mucho una vez por fiesta) se
  retan ("¡Esta pista es mía!" / "¡Ni lo sueñes!") y hacen un duelo de baile cara a cara de 9 s con los invitados de
  alrededor aplaudiendo; acaba con uno celebrando entre confeti y el otro quitándole importancia. Nunca con la policía
  en la fiesta ni con gente asustada cerca; si matas a uno durante el duelo se corta en el acto. Si acaba, el periódico
  puede contarlo (las noticias especiales del periódico son como mucho tres). Nada se guarda.
- **Distribución variable**: en 6 fiestas (HOUSE PARTY, MIAMI BEACH, GLOW NEON, ROOFTOP PARTY, CASINO y CRUCERO
  NOCTURNO) la mitad de las partidas cambian de sitio 2 o 3 muebles grandes (mesas, sofás, cama, tele, bufé, ruleta,
  tumbonas, socorrista...) entre 3 colocaciones preparadas a mano, para que el mapa no se aprenda de memoria. Nunca se
  mueven paredes, puertas, salidas, el inicio, el DJ, el escenario, el baño ni las barras. Cada colocación se
  comprueba al cargar (nada encima de nada, todo alcanzable); si no pasa, se juega la de siempre. Una fiesta corregida
  en el editor conserva siempre su mapa (`-layout N` fija la colocación en las capturas). Nada se guarda en la partida.

### Cambiado
- **Las fiestas a las que aún no has llegado son un secreto**: en la lista de fiestas (1 y 2 jugadores) una fiesta
  bloqueada sale solo como "???" con candado y un icono apagado, sin número, nombre ni descripción; el modo ALEATORIO
  solo juega escenarios de fiestas ya abiertas (o los extra que no son de la campaña). La partida guardada no cambia.
- **La PLAZA DE TOROS parece una plaza de toros**: ruedo redondo de arena amarilla con el rastrillado en anillos y los
  círculos de los tercios, barrera roja con remate ocre y burladeros, callejón, contrabarrera, tendidos de piedra en
  anillo con escaleras, galería de arcos blancos, tejado de teja, palco presidencial y portones de toriles, cuadrillas,
  arrastre y puerta grande. Las 4 salidas del ruedo siguen exactamente igual (sitio, tamaño y paso), igual que muros,
  zonas, objetos y tamaño del nivel; las gradas son solo dibujo y no cortan ningún paso.
- **Marcador de arriba a la izquierda más pequeño**: de 248x91 a 196x75 píxeles; gente, guardias y puntos en una sola
  fila (con iconos en vez de las palabras GENTE / GUARDIAS / PUNTOS), las bajas siguen en grande y las fichas de reto y
  cadena van junto al reloj (o en una fila propia solo si no caben).
- **Carpas de circo en el FESTIVAL**: las tiendas son ahora carpas de circo en pixel art, con rayas verticales rojas y
  blancas (también alguna azul o amarilla), cúpula puntiaguda con vuelo festoneado, entrada oscura en cuña y mástil con
  banderín. Mismo tamaño y colisión que antes.
- **Baños con rótulo "WC"**: las casetas portátiles, las cabinas de baño y los váteres de las casas llevan un rótulo
  "WC" (igual en español e inglés) para que se vea qué son. No cambia dónde se usan ni su colisión.
- **Muebles y barras de bar redibujados** en pixel art de paleta cálida, con contorno oscuro y sombreado de 2-3 tonos:
  sofás, sillones y sofás largos (en rojo, azul, verde y mostaza; los sillones y sofás largos ahora tienen 4 colores),
  cama, televisor con mueble, planta, lámpara de pie, estantería con libros, frigorífico, armario, silla, taburete rojo,
  mesa-barril y encimera. La barra de bebidas lleva pared de ladrillo (o azulejo en la blanca), estantes con botellas de
  colores, rótulo luminoso "BAR", grifos de cerveza, nevera de bebidas, guirnalda de luces y dos taburetes rojos. Mismo
  tamaño, colisión y sitios donde la gente se sienta o bebe.
- **Ya se puede matar a todos los artistas**: los músicos callejeros (guitarrista y cantante), el malabarista, el
  mimo, los camareros con bandeja, el conductor del coche averiado y el payaso y el mago decorativos de la FIESTA DE
  CUMPLEAÑOS mueren con el ataque normal: dejan cadáver y sangre, cuentan como asesinato (testigos, estrellas, racha)
  y su número termina limpio (el público se va, la bandeja cae, el compañero que queda se marcha). No cuentan para el
  total de la fiesta, igual que antes. Siguen igual, a propósito, el pintor subido a la escalera (solo se le mata
  tirándola) y los drones.
- **Helicópteros redibujados**: cuerpo con 3 tonos (techo claro, color, panza en el color de la franja), cristales
  azules con reflejo, capó del motor, mástil, cola con aleta y estabilizador, patines con soportes y contorno oscuro. El
  de policía es azul y blanco con una franja de cuadros y "POLICE" en la cola; el de alquiler de la llegada a la isla es
  naranja; el resto (negro y violeta, militar, SWAT, guardas, sanitario) conserva sus colores. Rotor principal de 2 palas
  que se ven girar sobre una estela suave (puntas rojas y blancas en el de policía) y rotor de cola en cruz. Mismo
  tamaño, ancla, sombra, rutas y helipuertos.
- **El equipo de televisión ya no va a la PISTA DE HOCKEY** (es un recinto cerrado): sigue viniendo a las fiestas
  animadas y con sitio (casa, playa, neón, París, feria, festival, skate, azotea, casino, autopista, cumpleaños, disco
  setentera y las ciudades nuevas). Ninguna fiesta tiene más sucesos que antes.

### Arreglado
- **Mandos que el juego no detectaba** (mandos genéricos por Bluetooth o USB, sobre todo en Mac): ahora cuenta
  cualquier mando conectado, también los que no tienen mapeo estándar (se leen con una distribución habitual: botones,
  gatillos, cruceta y stick izquierdo), se detectan al enchufarlos sin reiniciar y con 1 jugador vale cualquier mando.
  Los mandos que ya funcionaban siguen igual (mismo orden de Mando 1 / Mando 2 y mismos botones).

## [v1.4.0] - 2026-11-12 - medio

### Añadido
- **Nueva fiesta 7: ALCALÁ DE HENARES** (justo después de la Torre Eiffel; la Estación Espacial y la isla secreta
  siguen siendo las dos últimas): la plaza mayor al atardecer, con la fachada plateresca de la universidad, la iglesia
  gótica con rosetón y campanario, la torre almenada, los soportales con terrazas, casas con balcones y **cigüeñas** en
  sus nidos que castañean y aletean de vez en cuando. El DJ pincha en el templete (la pista está delante de su
  escalera), estatua en su jardín con vallitas, dos estatuas sentadas en un banco, puestos de mercadillo, árboles en
  maceteros, pasodoble, frases propias y medallas como el resto. Partidas guardadas: CampaignRev 5 mueve cada victoria
  a su fiesta (won_6..won_25 -> won_7..won_26) y abre Alcalá (sin ganar) a quien ya había ganado la Torre Eiffel; las
  correcciones del editor con el número antiguo siguen valiendo. Tus mp3 numerados del 7 en adelante pasan al número
  siguiente.
- **Nueva fiesta 14: GUADALAJARA** (justo después del Cementerio y antes del Circuito; el Barco Pirata y la Estación
  Espacial siguen siendo las últimas): la plaza al atardecer, con el monte y la silueta negra del toro, la casa rosa de
  la "Pastelería Mariam" con su toldo de rayas, la casa naranja de "Miel de la Alcarria", el palacio renacentista de
  piedra con su fachada de puntas de diamante y su portada, la iglesia de dos torrecillas, el panteón de cúpula gris con
  rosetón y el estadio morado con sus focos y su escudo, al que sube una escalinata. En medio, la **fuente octogonal**
  con surtidores y agua que se mueve; el DJ pincha en el **templete**, hay pérgolas con parras y bancos, puesto de miel,
  quiosco de prensa morado, estatua en su jardín vallado, terraza de la pastelería, pasodoble, frases propias,
  periódico y medallas como el resto. Partidas guardadas: CampaignRev 6 mueve cada victoria a su fiesta
  (won_15..won_26 -> won_16..won_27) y abre Guadalajara (sin ganar) a quien ya tenía abierto el Circuito; las
  correcciones del editor con el número antiguo siguen valiendo. Tus mp3 numerados del 16 en adelante pasan al número
  siguiente (el número cuenta también las dos fiestas retiradas).
- **Peluquería: "Calvo con melena"**: calvo por arriba y con una melena desde los lados y la nuca que llega hasta el
  suelo; se mueve al andar y se ve en las tres direcciones.
- **Periódico con las manos manchadas**: tras una matanza, al coger el periódico quedan huellas de pulgares y manos
  ensangrentadas en los bordes, más cuantas más víctimas tuvo la fiesta.
- **Militares y SWAT con metralleta** en las manos: alguna vez la usan, como mucho una ráfaga entre todos por aviso;
  después revisan la zona y se van todos hasta que los vuelvan a llamar.
- **Objetos con movimiento**: la noria y el tiovivo giran, los globos se mecen, el público de las gradas se mueve
  (cabezas, brazos arriba, saltitos), la bola de discoteca gira con destellos, el fuego de la chimenea parpadea, el
  agua de las fuentes corre, el gondolero rema, las tragaperras parpadean y la ruleta del casino gira con su bola.
- **Casino**: algunos invitados van a jugar a las tragaperras (giran los rodillos mientras juegan) y a la ruleta, se
  quedan un rato y a veces celebran ("¡PREMIO!", "¡Todo al rojo!").
- **Zonas VIP variadas**: ya no son siempre iguales; pueden ser rectangulares de varios tamaños, redondas, ovaladas,
  en L o una plataforma con escalones, según el espacio del nivel, y con más o menos seguridad (2 a 4 guardias).
- **Mini fiesta VIP**: a veces hay 2 o 3 VIP juntos en la zona, siempre con más guardias.
- **Estación espacial**: sin helipuertos (todo llega en nave); cohete, cúpula de cultivo, módulo, antena y ventanas
  con planetas; el fondo se mueve: estrellas que titilan, planetas que giran, satélites, naves que pasan y estrellas
  fugaces.
- **Barco pirata**: casi todos van de pirata (pata de palo, garfio, parche, loro; y disfraces de piratas de dibujos y
  de aventura gráfica), duelos de espadas y **duelos de insultos** de las aventuras piratas clásicas entre dos invitados
  (como mucho 2 a la vez, insulto y réplica en ES y EN), guardias piratas, barriles de dinamita (trampa), montones de
  tesoro y el mar con olas, delfín y una aleta de tiburón.
- **Disco setentera**: casi todos con afros enormes y tres pistas pequeñas iluminadas con dibujos propios que se mueven
  (rayos, cuadrados y flechas), donde la gente va a bailar.
- **Estación de esquí**: invitados en esquís o tabla, guerras de bolas de nieve, muñecos de nieve que se quedan y, como
  mucho una vez por fiesta, una **bola de nieve gigante** que baja por la pista y arrolla a los invitados.
- **Cumpleaños**: una troupe de payasos que hace malabares, perritos de globo, echa agua con la flor y un coche de
  payasos que va y viene.
- **Pista de hockey**: jugadores con stick que se pasan el disco (también a invitados) y a veces lanzan un cañonazo a
  alguien: duele y alguno muere (como mucho 3 por fiesta).
- **Árboles y arbustos variados**: además del de siempre, roble redondo, roble grande sombreado, abeto, abeto oscuro,
  abeto seco, cerezo en flor y pino torcido; arbustos redondos, con flores, con bayas, secos y de flor rosa. Cada nivel
  los elige según su tema (abetos secos en el cementerio, abetos en la nieve, cerezos en sitios japoneses...), con la
  misma huella, transparencia y viento que antes.
- **Cementerio**: siempre, al rato, salen **zombis** de las tumbas que se comen el cerebro de algunos invitados (como
  mucho 5 por fiesta; luego solo asustan), después aparecen dos **fantasmas** que solo asustan (la gente grita y huye)
  y llegan los **Cazafantasmos**, que los persiguen con sus rayos hasta atraparlos y, con la confusión, fríen a algún
  invitado (como mucho 3).
- **Skate park**: muros de ladrillo para pintar (el del fondo y uno suelto entre las barandillas) y en cada fiesta de
  1 a 3 **grafiteros** que dejan sus dibujos en ellos.

### Cambiado
- **La fiesta 4 (el rancho Diana / Bull's Eye) es ahora BARCELONA**: gran plaza de día con cielo azul, el mar con
  veleros y el hotel en forma de vela, el Tibidabo con su iglesia, su torre y un **teleférico de cabinas rojas que sube
  y baja**, el ayuntamiento con torre del reloj, la casa modernista de mosaico, el mercado de ladrillo con vidrieras,
  la Sagrada Família con su grúa y el Arc de Triomf (fondo pintado, no se entra). En la plaza: el gran **círculo de
  mosaico** es la pista (el DJ en su borde), dos **fuentes** animadas con parterres, terrazas, palmeras, árboles,
  farolas, bancos, el banco ondulado de mosaico, el quiosco azul de prensa, el pabellón del parque con tejado de
  mosaico y el ponche delante de la pista. **Banderas de España y de Cataluña** ondeando en el balcón del ayuntamiento
  y en dos mástiles. Música latina (reggaetón, por la rumba), frases, periódico, icono y sucesos de plaza (músico
  callejero, malabarista, mimo, tele, despedida, estatua viviente); fuera los del rancho (toro mecánico, póker, pintor,
  linterna, cola del váter, calavera). Mismo índice, icono interno y clave del editor: **las victorias, medallas y
  fiestas abiertas del rancho se conservan tal cual** (sin migración). Una corrección del editor guardada para el
  rancho ya no se aplica a Barcelona (el fichero no se toca).
- **TORRE EIFFEL pasa a llamarse PARÍS**: la torre sigue en su sitio con todos sus sucesos (grafitero, carrera de
  sacos...), y llega la ciudad: fondo pintado de noche con edificios haussmannianos (mansardas de zinc, buhardillas,
  chimeneas, balcones de hierro), el Sacré-Cœur en su colina, el Arco del Triunfo al final de una avenida y la
  **bandera de Francia** ondeando en un balcón y en un mástil; abajo, la planta baja de los comercios es un muro de
  verdad (el grafitero sigue teniendo pared). En la plaza: mesas de bistró con sillas de mimbre, boca de metro
  modernista, quiosco verde, cajas de libros de los bouquinistes, panadería con baguettes, farolas de época, un tiovivo
  que gira, un **acordeonista** y un **mimo** animados. Frases e icono nuevos; mismo índice, icono, medallas y
  partidas.
- **Circuito**: pasan coches muy rápido (más del doble que en la calle) y muy a menudo por la pista; si estás en la pista te avisa
  "¡COCHE!" al entrar cada uno. Fuera el puente gris del centro y las gradas de abajo.
- **Discoteca y Cine retirados**: ya no se juegan ni salen en la lista (la campaña queda en 24 fiestas, 26 con ALCALÁ DE HENARES y GUADALAJARA; la estación
  espacial sigue siendo la última). Tu partida no pierde nada: lo ganado allí se conserva y, si la siguiente fiesta
  que te tocaba era una de ellas, se abre la siguiente. Los interludios salen tras la 5.ª, 10.ª y 15.ª fiesta de la
  lista. El **detector de metales** pasa a la pista de hockey (y sigue en el casino).
- **Fuego más realista** (pirómano, cocinero, coches ardiendo, barbacoa y chimenea): llamas en capas (núcleo amarillo
  claro, naranja y bordes rojo oscuro), lenguas que ondulan y se desprenden, chispas que suben y se apagan y brasas en
  la base; nítido, sin escalados.
- **Icono del teléfono**: auricular con borde oscuro, sombreado y cable en espiral, del color de la cabina desde la
  que se llama (rojo como las cabinas rojas, amarillo desde la cabina amarilla de los técnicos), con rayitas de sonido
  al sonar y sin giros borrosos; también en el aviso sobre los teléfonos del nivel.
- **Música tras matar al DJ**: las seis canciones ahora son movidas (funk rápido, big beat, ska, salsa, disco funk y
  surf rock, de 116 a 126 bpm), con bajo y percusión con más energía, platillos al cambiar de sección, redobles y
  breaks, sin repetir el mismo compás.
- **Periódico**: gotas de sangre más grandes y más numerosas cuantas más víctimas.
- **Parches**: ya no hay parches entre versiones; cada versión trae el juego completo y UN parche desde la 1.0.0.
- **Policías por cuerpo**: policía 1 ó 2, FBI siempre 2, militares 3, SWAT 4 y Pawer Rangers 5; ninguno carga con
  cuerpos (solo los identifican e investigan la zona). Cada grupo se va COMPLETO (salvo los que hayan muerto), y
  cualquier grupo que pase un rato sin ver cadáveres ni sospechosos se marcha.
- **Estrellas del HUD**: tantas como tipos de policía tengas desbloqueados (con policía, FBI y militares, 3 como
  máximo y sin estrellas vacías de más).
- **OBJETIVOS > POLICÍAS** en orden fijo: Polis, FBI, Militares, SWAT y Pawer Rangers.
- **Detector de metales**: ya no pita cada vez; primero va un guardia de seguridad a mirar y, solo si sigue
  pitando, se avisa a la policía (sin esposas); después ya no manda a nadie más.
- **RACHA**: matar animales también suma (y las trampas siguen sumando).
- **Aviso de medalla** más pequeño que el de trofeo y con su propio sonido.
- Los **asesinos especiales** vienen un poco más a menudo (alrededor de 1 fiesta de cada 4).
- **Estación de tren**: música nueva y más movida (breakbeat) en lugar del rap, y pasan muchos más trenes, en tandas
  de 5 a 8 con pausas entre ellas (solo algunos paran a dejar gente).

### Arreglado
- **Título de la fiesta pegado al marcador**: el nombre grande del principio deja siempre al menos 12 px con el panel
  de arriba a la izquierda, en español y en inglés; un nombre muy largo (ALCALÁ DE HENARES) sale un tamaño menor.
- **Zona VIP vacía**: los asesinos de la fiesta y los caballos ya no matan a los guardias VIP ni al VIP, así que la
  zona nunca se queda sin gente por su cuenta.
- Ortografía de las citas con una letra cambiada: ahora la letra cambiada forma palabras correctas o juegos de
  palabras ("Yo soy tu madre", "¡No puedes posar!", "Hasta la pista, baby", "más allí", "Respeto mi autoridad",
  "Levitosa", "Tutatix", "Excedente") en vez de parecer erratas.
- Trofeos que saltaban solos: al abrir el juego en el menú, al empezar una fiesta sin hacer nada (avisos de la
  fiesta anterior que volvían tras el periódico) o repetidos; ahora cada trofeo se anuncia una sola vez.
- **Traje dorado estando esposado**: ahora cambia la ropa y quita las esposas, como un disfraz.
- **Trampas** que no afectaban a invitados rápidos (Sam-sam, César, Diego, los skaters) al pasar: el gas, los
  fuegos artificiales y el piano alcanzan siempre a quien las activa.
- **Escondidos bajo la mesa**: ya no se ven solo unos pies sueltos; se levanta el mantel dentro de la mesa y se ve
  al invitado agachado (cabeza y hombros).
- **Estadio**: el DJ pincha en el centro del campo, el campo ya no tiene vallas alrededor y se quitó la grada de abajo,
  que tapaba el juego.
- **Transparencias** (copas de árboles, tejados, toldos): se vuelven algo más transparentes y empiezan a hacerlo un
  poco antes de llegar, con un fundido suave.
- **Ponches** más céntricos (casa, crucero y la casa del modo aleatorio), junto a la pista y no en un rincón.
- **Edificios con una sola salida**: el rancho (salón y garaje), la discoteca y los edificios del modo aleatorio tienen siempre al
  menos dos salidas.
- Los invitados ya no pasean pegados al borde de arriba de la pantalla, donde casi no se les veía.
- **Ponches** de la fiesta de cumpleaños y de la disco setentera junto a las pistas, no en una esquina.
- **Pista de hockey y disco setentera**: dos entradas desde la calle (antes una sola, una trampa con la policía); la sala
  de la disco tiene una puerta lateral y sus paredes ya no dejan rendijas en las esquinas.
- **Cementerio**: además de los árboles secos tiene algunos árboles y arbustos vivos, con su estilo de cementerio.
- **VIP muerto con una trampa** (la explosión de una estufa, una barbacoa o un altavoz): ahora da su bonus y su cromo,
  como con el cuchillo.
- **El coche del futuro (la DeLorian) que despega** ya no atropella a nadie mientras sube por la acera (mataba a los
  obreros de las obras).
- **Pausa con dos jugadores**: el aviso "[E] ..." de un objeto ya no asoma por debajo del panel de pausa.
- Un invitado que muere sentado deja libre su asiento en el mismo momento.
- **Barbacoa**: el cocinero es el invitado que menos tiene que andar hasta la parrilla (no el más cercano en línea
  recta, que desde dentro de la casa daba la vuelta entera y el evento se perdía por el camino).
- **Payasos del cumpleaños**: cada número (malabares, globos) se hace en un sitio al que el payaso llega a tiempo;
  antes algunos se perdían por el camino y el de los globos podía no salir nunca.
- **Rancho (BULL'S EYE)**: la segunda puerta del garaje ya no queda tapada por un trozo de pared.
- **Modo sigilo en el Barco Pirata**: los setos que añade el modo ya no se pegan al ancla ni cierran el paso.
- **Cartel de inicio de fiesta**: la línea pequeña (tipo de fiesta y música) va debajo del título, lejos del borde de
  arriba y del panel del HUD; los mensajes bajan mientras se ve el cartel.
- **Cuadro de descripción de la fiesta**: ya no se mete bajo el panel del HUD (Parque de Atracciones, Estación de
  Esquí, Rooftop Party, Estación Espacial...); si el texto es largo se parte en dos líneas, siempre separado del panel.
- **Fiesta de cumpleaños con zona VIP**: la alfombra VIP ya no se lleva al mago de la fiesta, así que el número de
  magia lo hace él y no aparece un segundo mago.
- **Alcalá de Henares y Guadalajara**: la línea pequeña bajo el título lleva fondo oscuro y se lee sobre las fachadas.

## [v1.3.0] - 2026-11-11 - medio

### Añadido
- **Aviso de medalla** de bronce, plata y oro durante la fiesta, en cuanto la consigues (como los trofeos).
- **RACHA** de bajas limpias (que nadie ve): multiplicador de ×1,1 a ×1,5, contador bajo el jugador y su fila en
  el periódico.
- **Trampolín** en las piscinas: los invitados saltan con giro.
- **Equipo de limpieza** verde menta: recoge los cuerpos que ya se conocen o que no mataste tú y friega la
  sangre; se le puede matar.
- **Sillas, mesas, mesas largas con mantel** (sirven para esconderse), **bancos, hamacas y pufs** según el tema
  de la fiesta; los invitados se sientan a descansar.
- Sucesos de calle: **coche sin gasolina** con el conductor empujándolo y **taxi** que se lleva invitados (salen
  del objetivo y más tarde llegan otros).
- **Invitados disfrazados** de oso, vaca, pato y dinosaurio que bailan (+150 puntos).
- **Batallas de baile** entre invitados.
- **Cuenta atrás**: en 1 de cada 12 fiestas el local cierra a los 7-10 minutos; al llegar a 0 llega la policía en
  tropel y la fiesta se cierra.
- **Maleta olvidada** con premio, **estatua humana**, **cocinero** que provoca un incendio de verdad (con
  bomberos), **coro espontáneo**, **vendedor ambulante** con regalos (turbo, gorro, globo, limonada) y **dron con
  luces**.
- **Póker clandestino** entre invitados, **tarta explosiva** (trampa), **fotógrafo** del evento con flash,
  **pintor en una escalera** (solo se le mata tirando la escalera) y **guardia dormido** junto a una puerta.
- **Música al matar al DJ**: adiós al punk de bombo en cada tiempo que se repetía cada pocos segundos. Ahora
  suena una de seis canciones nuevas (lounge, funk, balada, disco suave, ambiente y bossa), de 70 a 100 s cada
  una, con melodía, acordes que cambian, partes distintas, pausas y redobles; a volumen algo más bajo, y nunca la
  misma dos veces seguidas. Los punk_1..6.mp3 que versiones anteriores dejaban en la carpeta DJ se retiran (se
  ignoran y el parche los borra); tus propios mp3 de esa carpeta siguen sonando.
- Más de 40 frases nuevas de **Murrey** y frases de los **patinadores** con muchos más trucos (heelflip, shove-it,
  grab, manual, mortal, barspin, tailwhip, sin manos, handplant, 540, caídas y combos); el **skate park** tiene
  siempre a los tres y van al bowl por turnos.
- **Toro mecánico** en la playa, el rancho, la feria, el festival y los cumpleaños: fila de hasta 4, montadas de
  hasta 20 s, caídas al colchón y vuelta a la fila.
- **Murga callejera** (cubo, cacerola, flauta, trompeta y kazoo), **pogos** de hasta 8 en círculo (discoteca, neón,
  festival, estadio, disco 70 y skate), **parejas de baile lento** con corazones y **la ola** en el estadio.
- **Concurso de comer** hamburguesas y perritos entre invitados gordos: hay ganador y el perdedor vomita.
- **Invitado con megáfono** (19 frases en bocadillos amarillos).
- Los invitados **acarician perros, gatos y caballos**; **lanzador de pelotas** para el perro; **patinador
  artístico** en las pistas de hielo.
- **Guardia con linterna** en las fiestas nocturnas: apágasela por la espalda con E.
- **Bola de espejos** con destellos en la casa, el neón, la discoteca, el casino, los cumpleaños y el crucero.
- **Obras en la calle**: obreros con taladros, conos, vallas y una tubería rota que echa agua; los coches se
  apartan. **Grúa de obra**: "[E] Soltar la carga" aplasta a quien esté debajo (cuenta como trampa).
- **Grafitero** con 15 diseños de pixel art que se quedan pintados en la fachada.
- **Carrera de sacos** en los sitios espaciosos.
- **Superhéroe aficionado**: se lanza a la piscina, salta bancos o vuela... y a veces se estrella.
- **Paraguas de colores** cuando hay tormenta (los rayos nunca caen cerca de un jugador).
- Rescates nuevos: **helicóptero sanitario** en la isla, **lancha de rescate** con escalera de cuerda en el Barco
  Pirata y **nave sanitaria** con luces en la Estación Espacial.
- Diego, César y Sam-sam salen **patinando** en una de cada dos fiestas (la 1, la 3, la 5...; en el skate park,
  siempre).
- La **conga** sale en casi todas las fiestas (35 %), con una versión corta donde no cabe la larga.
- **Detector de metales** en una puerta de algunas fiestas del casino, la discoteca y el cine: los invitados
  pasan sin más, pero si pasas tú (llevas el cuchillo) pita, parpadea en rojo y el guardia más cercano va a por ti
  con las esposas encima de tu cabeza; se le puede despistar como a cualquier guardia y no vuelve a pitar en 20 s.

### Cambiado
- **Mando estilo PlayStation** por defecto: X matar/aceptar, O usar/volver, Triángulo bailar, R1 correr,
  inmunidad en R2, START pausa y minimapa en Cuadrado. Los ajustes antiguos adoptan los nuevos sin perder los
  botones que cambiaste, y las pistas en pantalla muestran los botones del mando.
- Los **nombres de las bandas** también llevan una letra cambiada, igual en español y en inglés: Simple Pan,
  Sum 42, Blink-183, The Offsprung, Metalica, Billy Tallent, Lost Profets, Despistaus y The Beetles (cartel del
  escenario, fichas, periódico y textos). Tus mp3 de la carpeta "bands" siguen funcionando con el nombre de
  antes o con el nuevo. Lo mismo para algunos nombres reales que quedaban en descripciones y frases (una app de
  mensajes, un videojuego, una nave, personajes y lugares de series y películas: WatsApp, GTE 6...).
- El coche del interludio **"Otra fiesta más"** y el coche de policía de los recuerdos usan los modelos nuevos.
- Los sucesos de la fiesta llegan "a veces": con tantos nuevos, cada uno sale un poco menos (de media unos 4 por
  fiesta, peleas incluidas) y todos siguen apareciendo en su tipo de fiesta.
- La **policía** solo tapa los cuerpos y busca 10-15 s (antes 27-40 s).
- Las **ambulancias** se llevan los cuerpos un 40 % más rápido, y salen 2 si hay 5 cuerpos o más.
- El trofeo **"Noche de récord"** pide 6500 puntos.
- La noticia del periódico al morir el DJ ya no habla de punk rock (ahora suena lounge, funk o balada).
- Los **DJ/punk_*.mp3** se retiran del juego (el parche los borra).
- Más nombres y frases con una letra cambiada (Diablo de Tazmania, Cazafantasmos, Tuper, D'ohh, Hokaje...),
  también en citas de cine y series y en muletillas de personajes.
- LEEME y README explican el mapa del mando PlayStation.
- Las **peleas** salen algo menos (200 s de media entre una y otra).

### Arreglado
- **OBJETIVOS > POLICÍAS**: los cuerpos se consiguen en orden estricto por bajas (FBI 500, Ejército 1000, SWAT
  1500, Pawer Rangers 2000); un uniforme de trofeo ya no marca el cuerpo como conseguido y al cargar la partida
  se limpian las marcas prematuras.
- El perro Woof ya no se cuela como animal número 9.
- El váter portátil ya no mete a su invitado cuando hay alguien dentro.
- Con la carpeta assets cargada la **Estación Espacial** no se construía (el váter portátil exportado perdía su
  punto de uso).
- La **ambulancia** y la **policía** ya no llegan y se van sin hacer nada: el paramédico se lleva un cuerpo o
  examina el lugar al menos 6 s, y no se despachan sin objetivo.
- **CARRERA** contaba dos veces las bajas por veneno: ahora es una sola cifra.
- Los **rayos** de la tormenta nunca caen cerca de un jugador.
- La bandera de depuración **-band** no hacía nada.
- Los **patinadores de la calle** ya no atraviesan edificios: al asustarse huyen por su zona abierta y no entran a
  llamar por teléfono.
- Con 2 jugadores, el policía que detiene a uno ya no se vuelve al coche en el acto: se queda vigilando al detenido.
- En inglés salían en español las noticias del pirómano y "¡" en gritos cortos de famosos ("¡Soy Cornolio!"...).
- El cartel de la banda ya no se pega al HUD (Barco Pirata con 2 jugadores) y los bocadillos ya no tapan el HUD
  ni los carteles "[E] ..." de uso.
- Los textos "Ayuda a un VIP que da propina" y "Enter: ponértelo" muestran el botón del mando cuando juegas con
  mando.

## [v1.1.1] - 2026-11-11 - menor

### Arreglado
- El **marcador** de arriba a la izquierda (BAJAS, puntos...) vuelve a verse siempre: en la v1.1.0 no aparecía
  nunca porque cualquier invitado de esa esquina lo ocultaba. Ahora solo se oculta mientras un **jugador** pasa
  por debajo, y reaparece al salir (1 y 2 jugadores).

## [v1.1.0] - 2026-11-11 - medio

### Añadido
- **BARCO PIRATA**, fiesta nueva número 25: un galeón anclado en una bahía al atardecer, con cañones trampa, ron
  que se puede envenenar, un cofre del tesoro y un muelle donde atraca todo el mundo. La **Estación Espacial**
  pasa a ser la 26 y la isla secreta sigue aparte. Las partidas de la v1.0.0 se actualizan solas (revisión 3 de
  la campaña) sin perder nada.
- **Medallas** de bronce, plata y oro en cada fiesta de la campaña, según los puntos con los que la ganas
  (umbrales fáciles). Se ven al elegir la fiesta y al empezarla, y la medalla sale en el periódico.
- Trofeo **"Bañado en oro"**: oro en todas las fiestas de la campaña. Si ya tenías el menú de oro o el 100 %
  COMPLETADO, lo conservas.
- **Tormenta** en algunas fiestas al aire libre (en la estación de esquí, nevada) y **amanecer** en algunas
  fiestas nocturnas.
- **Granada de humo** que se recoge en algunas fiestas: 6 s de nube en la que nadie ve dentro (tú sí).
- **Disfraces temáticos** en algunas fiestas: parte de los invitados va vestida para la ocasión (playa, parque
  de atracciones, cementerio, esquí, casino y Torre Eiffel).
- **Capibaras**: animales tranquilos que aparecen a veces junto al agua o en el césped.
- **Parches de actualización**: además del juego completo, puede llegarte un zip pequeño con solo lo que cambia
  desde tu versión (con su LEEME_ACTUALIZAR.txt).

### Cambiado
- **Nombres**: todos los personajes, personas reales y marcas llevan una letra cambiada (Clara Croft, Flan Guys,
  Lionel Mesi...), y los nombres propios ya no se traducen (son los mismos en español y en inglés). La isla
  secreta es ahora el **PARQUE FIESTÁSICO** en la **ISLA NUBLADA**.
- Nombres: pilotos de F1 (Fernando Alonzo, Lewis Hamiltom, Max Verstapen, Charles Leclerk, Carlos Zainz), Pawer Rangers, la calavera Murrey y otras referencias (Shakiro, Endermon, DeLorian, hobit, Barrio Césamo, Tortugas Nimja) con una letra cambiada, iguales en ES y EN.
- **2 jugadores**: la ambulancia para revivir al compañero se puede usar **una vez por jugador y por fiesta**;
  el compañero se levanta unos 10 s después de que lleguen los sanitarios y un aviso claro dice qué hacer.
- El **HUD** se oculta mientras un personaje pasa por debajo, para no taparlo.
- La lista de **ELIGE LA FIESTA** tiene 10 filas por columna (caben las 26 fiestas) y muestra la medalla de cada una.

### Arreglado
- En Miami Beach y la Playa ya no se puede caminar por el mar.
- Al salir de un escondite ya no apareces en otro sitio (por ejemplo, dentro de un edificio): sales donde estabas.
- Vestuario: después de elegir personaje se puede volver atrás sin quedarse atascado.
- Los textos de "[E] Esconderse" y similares ya no se pisan entre sí.
- Textos en español que se colaban en la versión inglesa.

---

## [v1.0.0] - 2026-11-10 - grande

### Añadido
- **ITALIA**, fiesta nueva número 20 (justo después de la Autopista): una plaza italiana **de día**, con su
  propio decorado, invitados vestidos para la ocasión, torre inclinada y anfiteatro. La campaña pasa a 25 fiestas; las partidas guardadas se
  actualizan solas (revisión 2 de la campaña) sin perder nada.
- **T-Rex nuevo**, dibujado a mano en píxeles, y es el mismo en el nivel de la isla y en las escenas: el que
  se come la tarta tras los créditos, la cabeza en la ventana del vecino y la oveja que resulta ser un T-Rex.
- **Combate contra el T-Rex** en la isla: los militares y el SWAT le disparan y lo debilitan; los Rangers
  le pelean y a veces lo tumban.
- **Grupos de policía** (policía local, FBI, militares, SWAT y Rangers) que se reparten la fiesta
  **por tramos** de muertes según los que tengas desbloqueados; cada grupo ve más lejos, anda más rápido y
  trae más agentes.
- **Sospechoso equivocado**: de vez en cuando la policía culpa a alguien que pasaba al lado de un cuerpo.
- **Periódico**: más de 150 noticias nuevas por plantillas (se rellenan con lo que pasó en la fiesta) y una
  **edición final especial con foto** en el final secreto.
- **Pantalla FIN** con la calavera parlanchina: en el final secreto dice 42 frases propias y no deja
  volver al menú hasta pasados 20 s; en el final normal tiene sus propias frases y espera 8 s. Por abajo
  pasan los tres pequeños de la casa en monopatín y patinetes.
- **Música del menú**: el himno de la fiesta de al lado con el estribillo repetido, un bajón y una transición
  continua; una música distinta según el nivel del menú (normal, bronce, plata y oro).
- **Menú por niveles** (normal, bronce, plata, oro) según lo que llevas hecho, y **porcentaje de juego
  completado** bajo el contador de trofeos.
- **OBJETIVOS**: ventana de detalle al pulsar cualquier tarjeta o trofeo, y página CARRERA con los totales.
- **Vestuario > PERSONAJE**: elige con qué personaje juega cada jugador.
- **Ajustes del Jugador 2** con todas sus acciones y poderes.
- **Bandas** (Sum 42, Blink-183, Billy Tallent, Lost Profets, The Offsprung, Simple Pan, Metalica,
  Despistaus y Punk Sailor) con aspecto propio y los nombres reales de sus músicos.
- **Futbolistas**: Cristiano Ronalda, Lionel Mesi, Lamine Yamel y Kylian Mbapé como invitados.
- **Flan Guys**: 9 flanes como invitados, que también llegan en pandilla.
- **Animales**: cobayas en grupitos y caballos con jinete que pasan por la calle y atropellan.
- **Fiestas de aforo grande**: Parque de atracciones, Estación de esquí y Festival admiten 30 invitados más.

### Cambiado
- Coches, policía, ambulancia, limusina, barcos, naves, cohete y barco pirata **rediseñados** en un solo
  estilo de píxel.
- **Esposas** nuevas (el mismo dibujo en el HUD, sobre el sospechoso y en la ficha de carrera).
- **Muros de las casas** más gruesos y visibles; ya no se confunden con el suelo de fuera ni con una puerta.
- **Torre Eiffel** rediseñada: ahora se puede pasar por debajo de su arco. Los monumentos grandes ya no se
  vuelven transparentes como fantasmas.
- **Tazz** y el **canguro** con dibujo propio.
- **Tope de bajas**: 65 por fiesta (65 + 30 en las tres fiestas de aforo grande); con 2 jugadores, más.
- **Zombis**: aparecen más o menos en 1 de cada 6 fiestas.
- **Periódico**: la noticia principal de cada fiesta ya no cambia si vuelves a abrirlo.
- **Cualquier cadáver** que vea un invitado o un guardia se denuncia (peleas, coches, explosiones,
  animales...); solo tus muertes dan estrellas o te hacen sospechoso.
- **Márgenes revisados en todas las pantallas**: nada pegado a otra caja, a un título ni al borde.
- Modo DEBUG actualizado con todo lo nuevo (grupos de policía, Reto de hoy, escenas nuevas).

### Arreglado
- Ambulancias y barcos de la isla fiestásica: los sanitarios ya no desaparecen nada más bajar ni llegan
  ambulancias repetidas.
- Los cambios de pista de la música del menú ya no se cortan ni se pisan.
- Zombis con 2 jugadores: el zombi persigue al jugador más cercano, no siempre al primero.

---

## [v0.9.0] - 2026-11-09 - medio

### Añadido
- **Tres fiestas nuevas** antes de la Estación Espacial: **Fiesta de cumpleaños**, **Pista de hockey** (hielo
  que resbala) y **Disco setentera** (baldosas que se encienden con la música). La campaña pasa a 24.
- **Sucesos de fiesta**: conga, karaoke, barbacoa, mago, malabarista, mimo, músico callejero, fuegos
  artificiales, despedida de soltero, perro suelto, camareros, patinadores, equipo de televisión, filósofo,
  abuela marchosa, peleas, tiroteos, cola del baño, fotomatón, juego de las sillas y más.
- **Vida de la fiesta**: pequeños detalles que hacen que la fiesta parezca viva.
- **RETO DE HOY**: una fiesta al día, la misma para todos, elegida por la fecha.
- **OBJETIVOS** (antes Trofeos), con pestañas TROFEOS, PERSONAJES, VIPS, ASESINOS y POLICÍAS. Los personajes y
  asesinos se desbloquean **matándolos**; los uniformes de policía, **escapando**.
- **39 VIP nuevos** (50 en total), todos inventados.
- **Famosos con dibujo propio**: superhéroes, la familia amarilla de la tele, la esponja del mar, piratas de
  anime, tortugas nimja, guerreros de anime, un policía robot, un lord oscuro del espacio, un robot de los 80,
  un marsupial naranja, un robot de dibujos, el corredor azul y su amigo de dos colas, y más.
- **Asesinos nuevos**: el Doctor Pico y el Exterminador.
- **Animales salvajes**: ranas, ardillas, jabalíes, cocodrilos, guepardos y leones.
- **Memoria de los invitados**: quien te vio matar y sobrevivió te reconoce al repetir la fiesta.
- **Excusas** absurdas de los testigos, **alijos** escondidos en cajas y neveras, y **marcas** de explosiones
  e incendios en el suelo hasta el final de la fiesta.
- **Menú de pausa** (Continuar, Ajustes, Salir) y botón **ATRÁS** en todas las pantallas del menú.
- **Periódico**: premios en 2 jugadores, los sucesos de la fiesta, una línea de "racha" y papel desgastado.
- **Escena final en casa** antes del FIN del final secreto.
- Atardecer sobre el mar en las fiestas de playa y crucero.

### Cambiado
- La **partida guardada** se guarda protegida (cifrada y firmada) en lugar de en texto editable; las partidas
  antiguas se leen igual.
- **Tienda** más corta: solo lo mejor de cada tipo, con precios revisados.
- Las listas largas se desplazan solas al dejar el ratón en el borde.

---

## [v0.8.1] - 2026-11-08 - menor

### Añadido
- Toro nuevo dibujado en píxeles.
- Iconos de estado en el HUD y una flecha dorada sobre el jugador que se queda quieto ("¿dónde estoy?").
- Más noticias breves en el periódico.
- Tres trofeos secretos más.

### Cambiado
- Bailar cerca de alguien solo le molesta si insistes.
- La serpiente ya no sale en todas las fiestas (1 de cada 4) y el tanque, como mucho uno por fiesta.
- Las trampas matan a cualquiera que esté en su radio, no solo a invitados.

---

## [v0.8.0] - 2026-11-08 - medio

### Añadido
- **Nuevo nombre: Party Hardy**, con **icono nuevo** para el juego y el editor.
- **Policía**: las esposas significan "policía avisada"; antes sale una alerta (!) mientras el testigo no ha
  avisado. Cámaras de seguridad que giran en 8 fiestas.
- **Zonas VIP** ocasionales con guardias, invitación robable, relevo de guardias y traje dorado (8 s sin que
  nadie te vea). Registro de 11 VIP inventados.
- **Periódico** "El Diario de la Juerga" como pantalla de fin de fiesta: titular, noticia y cuadro de números.
- **Puntuación**: cadena de bajas, bonus por completar, por no ser visto y por rapidez, y modo **RETO**.
- **Trampas tipo mina**: se cargan y quedan armadas hasta que alguien se acerca.
- **Ayuda** con el botón "?" o F1, **minimapa**, mensaje de objetivo al empezar, **emotes** sobre los
  invitados, marca sobre los **últimos invitados** y **cámara lenta** en la última baja.
- **Álbum** de personajes y VIP y 10 **trofeos secretos**.
- Cinemáticas: interludios del barco y del globo nuevos, preludio del final y cabina de DJ gigante en la
  fiesta del final secreto. Apagones, fondos animados y huellas en el suelo.
- Modo **SIGILO** para 1 y 2 jugadores (solo en DEBUG).

### Cambiado
- HUD en un solo panel arriba a la izquierda.
- El asesino especial ya no viene a todas las fiestas (1 de cada 3).

---

## [v0.7.1] - 2026-11-04 - menor

### Arreglado
- Ajustes del menú de 2 jugadores y de la pantalla de las camas.
- Revisión de textos de la interfaz.

---

## [v0.7.0] - 2026-11-04 - medio

### Añadido
- **Dos jugadores** en el mismo ordenador (teclado y mandos), con esposas, detención y fuga, ambulancia para
  revivir al compañero, gags cooperativos y escenas propias.
- **Música por estilos**: cada fiesta tiene su género (reguetón en la playa, metal en el cementerio, vals en
  la Torre Eiffel...). Carpeta `intros` para poner tu propia música en las escenas.
- **Pirómano** que prende fuego a la fiesta, con fuego que se propaga un poco.
- Pantalla de título, **primera vez** con la intro, invitación a la isla e interludio del **cohete**.
- **Vestuario**: cada jugador se viste con lo que ha comprado.
- Entre 45 y 60 invitados por fiesta, con tope estricto.

### Cambiado
- La ventana se escala solo a tamaños enteros: letras nítidas.

---

## [v0.6.1] - 2026-11-04 - menor

### Arreglado
- Traducciones que faltaban.

---

## [v0.6.0] - 2026-11-04 - medio

### Añadido
- **Final oculto**: la isla del Parque Fiestásico, con su T-Rex, después de la Estación Espacial.
- **Historia**: intro, interludios entre fiestas, final y menú **ESCENAS** para volver a verlas.
- Homenaje a las aventuras gráficas de piratas, con la calavera que no para de hablar.
- Invitados esqueleto, cuerpos que se iluminan como rayos X al electrocutarse y pistas de skate hundidas.
- **Veneno** por dosis (bebida envenenada o ponche).
- Vehículos y naves vistos de frente y de espaldas; bocadillos que no se pisan.

### Cambiado
- Los famosos solo salen una vez por fiesta.
- Los objetos nunca se pisan entre sí y nadie se queda atascado.

---

## [v0.5.0] - 2026-11-02 - medio

### Añadido
- **Importar imágenes** (PNG, JPG o PDF) en el editor para crear personajes, objetos, animales y fondos.
- Cuadrícula y fondo transparente en el dibujo del editor.

---

## [v0.4.0] - 2026-11-02 - medio

### Añadido
- **Idiomas**: español e inglés (Ajustes > Idioma), con todos los textos, frases y nombres graciosos.
- **Editor renovado**: tipos de personaje y de objeto, escenarios con miniaturas, plantillas, generador y
  botón Probar.
- Carreteras de un carril dibujables en el editor, con tráfico.

### Arreglado
- Pared invisible que bloqueaba el paso.

---

## [v0.3.0] - 2026-11-01 - medio

### Añadido
- **Objetos usables** marcados con un rombo: bebida, veneno, disfraces.
- **Trampas** nuevas: fuga de gas, caja de fuegos artificiales y el piano que cae del cielo.
- Puntos por animales, cables cortados, cuerpos escondidos, veneno, disfraz y trampas.
- Los famosos hablan entre ellos y tienen momentos propios.

---

## [v0.2.0] - 2026-11-01 - medio

### Añadido
- **Campaña de 21 fiestas** en orden fijo, terminando en la Estación Espacial; la Autopista sustituye al
  supermercado y llega la Estación de tren con trenes.
- **Tienda**, **trofeos** (el último, "Leyenda de la fiesta", da cuatro poderes) y **sucesos a demanda**.
- **Bandas** que tocan en directo en algunas fiestas, con su propia pista de baile.
- **Teléfonos** que se pueden cortar y técnicos que los arreglan; baños en todas las fiestas.
- Animadoras, coches de carreras que cruzan la fiesta, manadas que se escapan y una serpiente por fiesta.
- Los tres pequeños sobre ruedas (monopatín y patinetes), más rápidos que nadie.
- Barcos y naves donde no hay carretera. Modo DEBUG.

---

## [v0.1.0] - 2026-10-27 - inicial

### Añadido
- Primera versión jugable: fiestas vistas desde arriba, el asesino entre los invitados, testigos que avisan
  a la policía, cuerpos que esconder y un enemigo especial que llega en coche fúnebre.
- Más de 300 diseños de personajes, todo el arte dibujado por código.
- 16 escenarios y escenario generado al azar con la tecla G.
- Animales (gato, pollitos, toro, elefante, jirafa, canguro, caballo, perro).
- DJ en todas las fiestas, música distinta por escenario y punk cuando matas al DJ.
- **Editor** de personajes, objetos, animales y escenarios (F2 desde el juego).
