# Ameriboard

> Versión beta funcional: [ver los dashboards digitales y EchoLink de HC1LNM](https://jjsc.ddns.net/ameriboard/).

Aplicación Angular servida por Go como un único binario, sin archivos web externos
en tiempo de ejecución.

Además de monitorear, incluye un [reflector YSF propio](#reflector-ysf-propio)
escrito en Go, con varias instancias, moderación y escucha en vivo.

> **Importante:** no hace falta tener todos los sistemas instalados. Si falta
> DVSwitch o TheLinkBox, los reflectores propios siguen funcionando. El
> [puente EchoLink ⇄ YSF](#puente-echolink--ysf) es opcional, necesita ambos y
> solo funciona con los reflectores YSF propios en Go.

## Índice

- [Instalación](#instalación)
  - [Actualizar en Debian 10](#actualizar-en-debian-10)
- [Desarrollo y compilación](#desarrollo-y-compilación)
- [Configuración](#configuración)
  - [Escucha en vivo de DVSwitch](#escucha-en-vivo-de-dvswitch)
  - [Escucha en vivo de YSF C++ y pYSF](#escucha-en-vivo-de-ysf-c-y-pysf)
  - [Escucha en vivo de NXDN](#escucha-en-vivo-de-nxdn)
  - [Escucha en vivo de EchoLink](#escucha-en-vivo-de-echolink)
- [Reflector YSF propio](#reflector-ysf-propio)
  - [Crear un reflector](#crear-un-reflector)
  - [Conectar una Pi-Star](#conectar-una-pi-star)
  - [Tarjeta del dashboard](#tarjeta-del-dashboard)
  - [Moderación](#moderación)
  - [Puentes entre instancias](#puentes-entre-instancias)
  - [Puente EchoLink ⇄ YSF](#puente-echolink--ysf)
  - [Escucha en vivo](#escucha-en-vivo)
  - [Archivos y problemas frecuentes](#archivos-y-problemas-frecuentes)
- [Sitios remotos y perfiles](#sitios-remotos-y-perfiles)
- [Instalación como servicio](#instalación-como-servicio)
  - [Proxy inverso](#proxy-inverso)
- [Distribución](#distribución)

Una práctica muy recomendada es poner en un mismo server estos tres softwares, reflectores, dvswitch y echolink, ejemplo: YSF y NXDN fuentes en [DVReflectors](https://github.com/nostar/DVReflectors), Echolink/IRLP [TheLinkBox](https://github.com/skiphansen/thelinkbox), [DVSwitch](https://github.com/dvswitch) de modo que se pueda optimizar el funcionamiento de los mismos, la opción de hacer puentes en DVSwitch para las diferentes modalidades consistes en crear directorios de MMDVM_BRIDGE con sufijos que los identifiquen y configurar los puentes de las stanzas deseadas invirtiendo los puertos tx y rx. 
```
//Debian 12
wget http://dvswitch.org/bookworm
chmod +x bookworm
./bookworm
apt install dvswitch-server

// Debian 13
wget http://dvswitch.org/trixie
chmod +x trixie
./trixie
apt install dvswitch-server
``` 

Maneja tres logs fundamentales mas populares, YSF, Echolink (instalado en linux con TLB) y DVSwitch Server, sección MMDVM_BRIDGE, detecta puentes entre de modalidades con el criterio explicado anteriormente.

## Instalación

Paquetes Debian disponibles para `arm64` y `amd64`, en ese repositorio ya están compilados y listos para ser instalados:

```bash
curl -fsSL https://raw.githubusercontent.com/jjsainzc/repo-deb/main/hc1lnm.gpg \
  | sudo gpg --dearmor --yes -o /usr/share/keyrings/hc1lnm-archive-keyring.gpg

echo "deb [signed-by=/usr/share/keyrings/hc1lnm-archive-keyring.gpg arch=$(dpkg --print-architecture)] https://jjsainzc.github.io/repo-deb/ ./" \
  | sudo tee /etc/apt/sources.list.d/amerinet.list

sudo apt update
sudo apt install ameriboard
```

> **NOTA:** Si lo va a usar en Raspberries o Thin Clients (ej. Dell Wyse), recomiendo use la instalación previamente descrita.
> Si usted es desarrollador con conocimientos de Node.js/Angular/Go Language entonces este repositorio le puede servir.

### Actualizar en Debian 10

Debian 10 ya no recibe soporte general de seguridad. Para actualizar los índices
de Amerinet y después actualizar una instalación existente de Ameriboard:

```bash
sudo bash <<'EOF'
set -euo pipefail

key_source=$(mktemp)
key_binary=$(mktemp)
trap 'rm -f -- "$key_source" "$key_binary"' EXIT
curl -fsSL https://raw.githubusercontent.com/jjsainzc/repo-deb/main/hc1lnm.gpg -o "$key_source"
gpg --dearmor --yes -o "$key_binary" "$key_source"
install -m 0644 "$key_binary" /usr/share/keyrings/hc1lnm-archive-keyring.gpg

sed -i 's|^deb .*jjsainzc\.github\.io/repo-deb|# &|' /etc/apt/sources.list
find /etc/apt/sources.list.d -maxdepth 1 -type f -name '*.list' \
  -exec sed -i 's|^deb .*jjsainzc\.github\.io/repo-deb|# &|' {} +
echo "deb [signed-by=/usr/share/keyrings/hc1lnm-archive-keyring.gpg arch=$(dpkg --print-architecture)] https://jjsainzc.github.io/repo-deb/ ./" \
  > /etc/apt/sources.list.d/amerinet.list

apt-get update -o Dir::Etc::sourcelist="/etc/apt/sources.list.d/amerinet.list" \
  -o Dir::Etc::sourceparts="-" -o APT::Get::List-Cleanup="0"
apt-get install --only-upgrade -y ameriboard
EOF
```

El procedimiento comenta las entradas antiguas de este repositorio en
`sources.list` y los archivos `.list`, y reemplaza `amerinet.list`. Revisa
manualmente cualquier entrada antigua en formato `.sources`. La opción
`--only-upgrade` no instala Ameriboard si aún no está instalado. La instalación
puede utilizar los índices previamente disponibles de otros repositorios para
resolver dependencias.

## Desarrollo y compilación

Se necesitan Go 1.26.4 o posterior y una versión de Node.js compatible con Angular
22 (por ejemplo, Node.js 24). Desde la raíz del proyecto:

```bash
npm ci
npm run build
go test ./...
go build -o ameriboard ./cmd/ameriboard
./ameriboard
```

La aplicación está disponible en `http://127.0.0.1:8087/ameriboard/`. Angular se
compila en `internal/web/dist` y Go lo incorpora al binario: repita `npm run build`
antes de compilar Go después de modificar el frontend. Para trabajar únicamente
en la interfaz, `npm start` inicia el servidor de desarrollo de Angular en
`http://localhost:4200/`; su proxy envía `/api` al servidor Go en el puerto
8087 con el `BASE_PATH` predeterminado. Arranque también el servidor Go y, si
utiliza otro puerto, actualice `proxy.conf.json` para desarrollo.
El pie de página muestra la versión incorporada al binario por GoReleaser;
en compilaciones locales sin versión indicada muestra «desarrollo».

Para depurar Angular y Go juntos en VS Code, instale las extensiones Angular y Go
(incluido Delve) y seleccione **Angular + Go** en Ejecutar y depurar. Esta
configuración inicia Angular en el puerto 4200 y Go en el 8087; ambos puertos
deben estar libres. Los perfiles y credenciales de depuración se guardan por
separado en `tmp/debug-state`, pero el backend sigue consultando los archivos y
servicios locales configurados.

## Configuración

El servicio carga `/etc/ameriboard/ameriboard.yaml`. Sin `-config`, el binario
usa los valores predeterminados y las variables de entorno indicadas abajo.
Cuando se utiliza un YAML, los campos presentes tienen prioridad sobre el
entorno.

| Campo YAML | Variable de entorno | Valor predeterminado |
| --- | --- | --- |
| `listen_addr` | `LISTEN_ADDR` | `127.0.0.1:8087` |
| `base_path` | `BASE_PATH` | `/ameriboard` |
| `title` | `DASHBOARD_TITLE` | `Ameriboard` |
| `subtitle` | `DASHBOARD_SUBTITLE` | `Panel de monitoreo de YSF, EchoLink y DVSwitch` |
| `badge` | `DASHBOARD_BADGE` | vacío |
| `ysf_reflector` | `YSF_REFLECTOR_ID` | `74001` |
| `tgif_talkgroup` | `TGIF_TG` | `7401` |
| `bridge_callsign` | `BRIDGE_CALLSIGN` | vacío (compatibilidad) |
| `ysf_log_dir` | `YSF_LOG_DIR` | `/var/log/YSFReflector` |
| `ysf_reflector_config` | `YSF_REFLECTOR_CONFIG` | `/etc/YSFReflector.ini` |
| `pysf_reflector_config` | `PYSF_REFLECTOR_CONFIG` | `/opt/pysfreflector/pysfreflector.ini` |
| `pysf_reflector_service` | `PYSF_REFLECTOR_SERVICE` | `ysfreflector` |
| `dmr_log_dir` | `DMR_LOG_DIR` | `/var/log/mmdvm` |
| `echolink_command` | `ECHOLINK_COMMAND` | `tlbcmd` |

Ejemplo: `BASE_PATH=/panel LISTEN_ADDR=127.0.0.1:8087 ./ameriboard`.
Los badges de puentes configurados se obtienen de `DVSwitch.ini` en los
directorios `/opt/MMDVM_Bridge*`: dos modalidades forman un puente cuando sus
puertos `txPort` y `rxPort` están invertidos en el mismo archivo. Se reconocen
DMR, D-Star (`DSTAR`), NXDN, P25 y YSF; se ignoran `Quantar_Bridge`, la
sección `QUANTAR` y las líneas comentadas.
Esto identifica una configuración, no confirma que el puente esté ejecutándose.
El estado de un puente no se infiere a partir de las conexiones YSF.
El proxy inverso, si se utiliza, debe conservar el prefijo en la ruta enviada a
Go. La verificación de salud está en `/healthz`; la API de telemetría está en
`<BASE_PATH>/api/reflector-status`.
El reporte de conectados YSF incluye las direcciones IP registradas por el
reflector; serán visibles para quienes puedan acceder al dashboard.
En las tablas de conectados YSF y NXDN, «Tipo» se infiere de la dirección:
las conexiones de loopback se muestran como «Puente» y las demás como
«Estación»; esto no confirma la configuración real del equipo.
Los directorios de logs deben existir y ser legibles para el usuario del
servidor. La tabla DVSwitch toma la modalidad del registro de cada transmisión
y solo presenta las modalidades que aparecen en el log configurado en
`dmr_log_dir`. Acepta transmisiones locales (`Begin TX`/`TX state = OFF`) y de
red (`received ...`/`end of transmission`). Origen se muestra como `—` si el
log no lo proporciona; pérdida y BER se completan cuando están presentes.
El nombre se obtiene consultando el indicativo (o el DMR ID numérico) en el
API público de radioid.net; los nombres encontrados se guardan en
`radioid_names.json` dentro de `--state-dir` y se reutilizan sin volver a
consultar. Los indicativos desconocidos se consultan en segundo plano y
aparecen en el siguiente sondeo; si la consulta falla o no hay resultado se
muestra `—` y se reintenta tras 15 minutos.
En encabezados D-Star, si `CQCQCQ` va seguido de `via ...`, el destino muestra
solo ese sufijo.
El encabezado YSF toma el nombre, ID y descripción de `[Info]` en
`ysf_reflector_config`. Las rutas predeterminadas `/etc/YSFReflector.ini` y
`/etc/YSFreflector.ini` se admiten para instalaciones existentes; si la ruta
configurada no existe, se intenta la otra. Su puerto se muestra solo si `netstat` o `ss` identifica
el proceso YSF en un socket UDP; de lo contrario se muestra `—`. Para pYSF se
busca el INI en el `ExecStart` del servicio configurado y, si no se encuentra,
se usa `pysf_reflector_config`; de él se leen nombre, ID, descripción, puerto y
ruta de logs.
Las secciones del reflector C++, de pYSF y del
[reflector propio](#reflector-ysf-propio) son independientes. Una sola tarjeta
«CONECTADOS YSF AHORA» suma las conexiones de todos ellos y se oculta si no hay
ninguno.
En sus tablas de conectados, «Gateway» identifica la conexión y «Indicativo»
muestra cada origen con transmisión reciente asociada a esa conexión, con su última
actividad por pareja indicativo–gateway. Estas filas no representan conexiones adicionales.
Si no hay una asociación inequívoca, se muestra el identificador de la conexión
en ambas columnas; esto no confirma el origen de una transmisión.
El C++ requiere un proceso `YSFReflector` activo y logs legibles; pYSF requiere
que el servicio configurado esté activo y su proceso principal ejecute el programa
Python del reflector. Se reconoce también el arranque directo mediante su
shebang, aunque Linux nombre el proceso `YSFReflector` en vez de `python3`.
Los logs antiguos o un servicio C++ no activan pYSF.
Para NXDN se lee el TG de `/etc/NXDNReflector.ini` y los registros
`/var/log/NXDNReflector-YYYY-MM-DD.log` o `/var/log/NXDNReflector.log`.
El usuario del servicio necesita acceso de lectura. La sección aparece cuando
existen el INI y al menos uno de esos registros; esto no confirma que el
reflector esté activo. Las conexiones se reconstruyen a partir de las listas y
los eventos disponibles en esos logs; su total aparece en la tarjeta de
conectados NXDN. Los últimos escuchados muestran la
transmisión más reciente de cada indicativo en las últimas 24 horas, con
duración desconocida si falta el final de transmisión.
La fecha y hora DVSwitch se muestran en formato día/mes/año y en la zona
horaria del servidor que genera los datos.
Las tablas de conexiones y actividad muestran hasta 25 registros por página.
Cuando hay más de 25 registros se habilitan la búsqueda y la navegación; se
puede elegir entre 5, 10 y 25 registros por página. La búsqueda de actividad
DVSwitch está disponible también con menos registros. La actividad YSF y DVSwitch
comprende los registros disponibles de las últimas 24 horas; YSF conserva la
transmisión más reciente de cada indicativo.
Cuando falta una fuente, el dashboard oculta sus tablas y tarjetas sin mostrar
avisos; las demás fuentes continúan funcionando. Los últimos escuchados YSF
pueden mostrarse con datos del log DVSwitch, aun sin el log del reflector YSF.
Si TLB no está en ejecución o EchoLink no está disponible se ocultan todas sus
tarjetas, tablas, tiempo de actividad y menús, también para administradores,
pero se conserva el historial guardado. Reaparecen en el siguiente sondeo que
confirme disponibilidad. Las estaciones conectadas se consultan con `users -T`
para mostrar primero la de transmisión más reciente en cada sondeo.
Su leyenda de atributos está disponible junto a la
tabla cuando EchoLink responde. El dashboard también conserva los últimos
indicativos desconectados, la fecha y hora de desconexión y la duración de la
sesión en `echolink-history.json` dentro de `--state-dir` (por defecto
`/var/lib/ameriboard`). La desconexión se detecta en el siguiente sondeo, cada
5 segundos; la duración se cuenta desde la primera lectura que observó la
conexión. El archivo conserva el inicio de sesiones activas para continuar el
cálculo si se reinicia el servicio.
Las tablas de conectados y últimos escuchados incluyen el número de nodo cuando
está disponible. Ameriboard consulta el mismo directorio público de EchoLink
que `scripts/get_echolink_data.sh` al iniciarse y cada 15 minutos mientras
EchoLink está habilitado. Guarda el catálogo acumulado en `echolink_nodes.json`
dentro de `--state-dir`, conservando los indicativos que ya no están conectados.
Después de cada actualización del catálogo se completan y guardan los números
que faltan en el historial, aunque no haya un navegador abierto o TLB esté
detenido. No se reemplazan los números existentes ni se modifican las fechas o
duraciones. Si no se conoce el nodo, se muestra «—» y se vuelve a comprobar en
la siguiente actualización. Un fallo de descarga se registra y mantiene
el último catálogo guardado. El archivo generado manualmente por el script es
una instantánea, no debe sobrescribir el catálogo acumulado.

Al buscar un nodo para conectar, primero se consulta el catálogo local (por
indicativo, número o ubicación). Si no hay coincidencias o el catálogo aún no
está disponible, se consulta el buscador público de validación de EchoLink,
que acepta indicativos, números y conferencias, incluidas estaciones fuera de
línea. El respaldo no proporciona ubicación ni estado; guarda los indicativos
y números encontrados en el catálogo, sin sobrescribir entradas existentes,
para que permanezcan disponibles tras reiniciar. No modifica el historial.
Depende de Internet y registra y muestra los fallos de consulta o guardado;
está limitado a tres segundos y a 30 resultados.

### Escucha en vivo de DVSwitch

El botón **Escuchar en vivo** de DVSwitch reproduce la salida RX Audio del
Analog_Bridge principal (`/opt/Analog_Bridge/Analog_Bridge.ini`). Es la misma
fuente PCM que usa WebProxy: no reúne necesariamente el audio de otros puentes
independientes. El receptor lee `pcmPort` de `[GENERAL]` y captura únicamente
ese tráfico en loopback, sin ocupar el puerto ni modificar WebProxy o el puente.

La escucha requiere Linux con `CAP_NET_RAW` para el proceso de Ameriboard; el
servicio Debian empaquetado se ejecuta como root. La captura se comparte entre
oyentes y se cierra cuando sale el último. Como las otras escuchas, usa la URL
del panel, permite solo una fuente por pestaña y requiere que ambos servidores
tengan esta función en perfiles remotos. Se desactiva con el monitoreo DVSwitch
o con `listen_live_enabled: false`. Revisa el registro si no está disponible.

### Escucha en vivo de YSF C++ y pYSF

El botón **Escuchar en vivo** de cada tarjeta YSF C++ o pYSF reproduce las llamadas
DN (V/D modo 2) del reflector. Los modos de voz distintos de DN, como VW, no
se decodifican y muestran un aviso mientras se escucha. La escucha pYSF es
experimental y requiere validación con transmisiones reales.

Ameriboard lee el puerto de `[Network]` en `ysf_reflector_config` para C++ o en
el INI del servicio pYSF (con respaldo en `pysf_reflector_config`) para Python, y crea
una conexión temporal de solo recepción por loopback. Los oyentes del mismo
servidor comparten la conexión, que se cierra al desconectarse el último.
Puede aparecer en el reflector como `AMBY…`. No necesita DVSwitch, FFmpeg
ni dispositivo de audio en el servidor; el sonido se reproduce en el navegador
por la misma URL del panel. Para un perfil remoto, ambos servidores deben tener
esta función instalada. Solo suena una fuente por pestaña.

La escucha es pública en el sitio local y en perfiles visibles; los perfiles
ocultos requieren sesión de administrador. Desactivar el monitoreo YSF o
configurar `listen_live_enabled: false` también desactiva la escucha. Usa HTTPS
y revisa el registro de Ameriboard si el reflector no responde.

### Escucha en vivo de NXDN

En la tarjeta NXDN, pulsa **Escuchar en vivo** para recibir el tráfico del
reflector local, o el del perfil remoto seleccionado. Ameriboard usa el puerto
y el TG de `/etc/NXDNReflector.ini` en el servidor que aloja el reflector.
El decodificador está integrado en el mismo binario y no necesita DVSwitch,
FFmpeg ni hardware de audio en el servidor. El audio se reproduce en el navegador
mediante la misma URL del panel; para perfiles remotos ambos servidores deben
tener esta función instalada.

Los oyentes comparten una conexión temporal de solo recepción al reflector,
que se cierra cuando se desconecta el último. La conexión aparece en los
registros del reflector con un identificador temporal `AMBN…`. Solo puede sonar
una fuente de escucha por pestaña: al iniciar NXDN se detiene EchoLink y
viceversa. La escucha es pública para el sitio local y los perfiles visibles;
los perfiles ocultos requieren sesión de administrador. Desactivar el monitoreo
NXDN o configurar `listen_live_enabled: false` también desactiva su escucha.
Usa HTTPS y revisa el registro de Ameriboard si el reflector no responde.

El decodificador incluye mbelib bajo licencia ISC. Su autor advierte que AMBE
puede estar sujeto a patentes; consulta los avisos incluidos en el paquete.

### Escucha en vivo de EchoLink

Si el [puente EchoLink ⇄ YSF](#puente-echolink--ysf) está activo, esta escucha
reproduce también lo que llega desde YSF.

Listen Live está habilitado por defecto cuando TLB está disponible.
El decodificador GSM está integrado en Ameriboard. Para proteger RTP,
Ameriboard usa `iptables` si está disponible y, si no, configura nftables
directamente mediante el kernel, sin instalar herramientas adicionales. Si no
puede establecer la protección, la escucha no se inicia y se registra el error.
El paquete Debian no requiere ni instala `iptables` automáticamente y no cambia
los repositorios del sistema.

Para desactivar la escucha de EchoLink, NXDN, YSF y DVSwitch o cambiar el puerto de EchoLink, configura
`/etc/ameriboard/ameriboard.yaml`:

```yaml
listen_live_enabled: false
listen_live_port: 34140
```

Reinicia **solo Ameriboard** para aplicar la configuración. El puerto debe ser
par, estar libre junto con el siguiente y no estar utilizado por otra instancia.
Ameriboard necesita permisos para administrar reglas de cortafuegos; si faltan
soporte del kernel o permisos, mostrará el error en el registro o al
iniciar la escucha. El servicio empaquetado se ejecuta con privilegios de root.
Si TLB o alguna dependencia no están instalados, Ameriboard continúa funcionando
y registra que Listen Live no está disponible.

El botón **Escuchar en vivo** aparece en la tarjeta de EchoLink; vuelve a
pulsarlo para detener la escucha. El medidor muestra el nivel digital en dBFS:
amarillo por debajo de −33, verde entre −33 y −14 (inclusive), y rojo por
encima de −14.
Junto al botón de escucha, cualquier visitante puede ajustar el volumen
entre 0 % y 300 %. Se guarda solo en ese navegador y se aplica a todas las
modalidades y sitios, sin cambiar el nivel mostrado ni el audio de otros
visitantes. El valor inicial es 100 %; subirlo demasiado puede causar distorsión.
La escucha es pública en el sitio local y en los perfiles visibles; para un
perfil remoto, Listen Live también debe estar disponible en ese servidor. Los perfiles
ocultos siguen requiriendo la sesión de administrador local. Al cambiar de
sitio se detiene la reproducción anterior. Se recomienda usar HTTPS.
Al volver a entrar, un aviso indica si Ameriboard mantiene una conexión de
escucha compartida; puedes unirte con el botón sin detener a otros oyentes.
El estado se actualiza periódicamente y los perfiles remotos necesitan esta
misma función en su servidor. El aviso no detecta conexiones huérfanas en TLB
que hayan quedado tras reiniciar Ameriboard o fallar la limpieza.

Ameriboard crea una conexión RTP/GSM temporal y exclusivamente receptora hacia
TLB por loopback, sin modificar sus fuentes ni reiniciarlo. No requiere tarjeta
de sonido, PulseAudio ni módulos de audio del kernel. Mientras está activa,
una regla temporal bloquea los puertos RTP para tráfico externo; el navegador y
los perfiles remotos usan el proxy HTTP(S) existente, sin abrir puertos web
adicionales. Apache y Nginx deben utilizar las configuraciones de proxy
actualizadas incluidas en el paquete. TLB debe permitir una conexión adicional
y tener activado el enlace entre conferencias (`LinkConferences`).
Todos los oyentes de un servidor comparten una sola conexión a TLB, no una por
persona; se cierra cuando termina el último.
Durante los silencios se envía audio silencioso para facilitar que el proxy
detecte una desconexión. El registro de Ameriboard indica si se liberaron los
puertos RTP o si no se pudo confirmar la desconexión.
La estación temporal se excluye de las tablas y del histórico de Ameriboard
mientras se administra la conexión, pero sigue siendo visible en TLB y en otros
clientes que consulten directamente a TLB. Su descripción corta es «Listen-live»,
aunque la información mostrada depende del cliente. No se eliminan
registros anteriores.

Si Ameriboard termina de forma abrupta, la regla puede permanecer para evitar
exponer RTP y la siguiente escucha indicará un error. Consulta el registro de
Ameriboard para identificar la conexión temporal `AMBL…`, desconéctala de TLB
y verifica que los dos puertos estén libres antes de retirar la regla
`ameriboard-listen-live` de la tabla `raw` de iptables o la tabla nftables
`ameriboard_live_<puerto>`.

Tras iniciar sesión como administrador con el botón **Admin**, el menú
**Administración** permite gestionar sitios, gestionar los reflectores YSF propios o cerrar sesión. En la tabla de
conectados EchoLink se puede silenciar o reactivar audio (rojo indica silenciado,
verde indica audio habilitado), desconectar y banear cada estación. Las opciones
generales permiten conectar, enviar mensajes y consultar la lista de baneados
para desbanear indicativos. Los mensajes no admiten punto y coma ni saltos de
línea, para evitar que se interpreten como comandos adicionales.
En **Conectar**, **Buscar nodo** consulta el catálogo del sitio seleccionado por
indicativo, número o ubicación. Seleccionar una coincidencia coloca su número
en el destino; también se puede escribir un destino directamente. La búsqueda
devuelve hasta 30 resultados y puede incluir entradas históricas que no estén
conectadas en ese momento.
Los indicativos y nombres de conferencias se muestran en mayúsculas. En las
acciones y en los argumentos de indicativo de los comandos habituales de
EchoLink también se convierten automáticamente, sin modificar mensajes,
direcciones ni opciones de los comandos.

En **Opciones → Comandos**, los administradores pueden escribir un comando
de theLinkBox sin anteponer `tlbcmd` (el punto inicial es opcional), consultar
la ayuda y ver el resultado o error en la misma ventana. Se acepta un comando
por solicitud, sin punto y coma ni saltos de línea. La ventana no admite
`admin`, `sysop`, `quote` ni `chat`; para conectar o desconectar se usan las
acciones existentes, que mantienen coherentes las conexiones permanentes.
No es necesario introducir la contraseña de sysop en esta ventana. No se deben
introducir contraseñas: los argumentos de procesos pueden ser
visibles en el servidor. Algunos comandos modifican o detienen el servicio;
comprueba sus efectos antes de ejecutarlos. El texto y la respuesta de los
comandos introducidos en esta ventana no se registran en el log.

Al conectar se puede marcar **Permanente**. Ameriboard guarda hasta 32 destinos
en `echolink-permanent.json` dentro de `--state-dir`, los supervisa y los
restaura al reiniciar. Si un destino no está registrado en theLinkBox,
Ameriboard intenta conectarlo y vuelve a comprobarlo cada 12 segundos, incluso
después de una desconexión o un reinicio de theLinkBox.
La ventana **Conexiones permanentes** muestra el estado, la última conexión
observada y el último intento realizado por Ameriboard; también permite eliminar
el destino y desconectarlo. Desconectar desde la tabla también elimina el
destino permanente. Si theLinkBox ya tiene la conexión pero todavía no recibe
respuesta (`x`), se muestra como esperando y theLinkBox gestiona sus propios
reintentos. La hora del último intento mostrado corresponde a Ameriboard, no a
los intentos internos de theLinkBox.
Para acciones en perfiles remotos se requiere la contraseña
de administrador del sitio remoto; los tokens antiguos solo permiten consultar
telemetría. Las solicitudes y los resultados de `tlbcmd` se registran en el
servidor que ejecuta la acción; para perfiles remotos, revisa también los
registros del servidor remoto. Ameriboard no registra deliberadamente las
credenciales ni el texto de los mensajes. La respuesta se omite para mensajes y cuando hay argumentos
adicionales en el comando configurado. En los demás casos puede contener
indicativos u otros datos sensibles del servicio: revísala antes de compartirla.
Un proceso finalizado no garantiza por sí solo que theBridge haya aceptado la
operación; revisa la respuesta registrada.

## Reflector YSF propio

Ameriboard incluye un reflector YSF escrito en Go que se ejecuta dentro del mismo
servicio: no hay que instalar otro programa ni crear archivos INI. Es
independiente de YSFReflector (C++) y pYSFReflector (Python), cuyo monitoreo se
mantiene. Permite:

- varias instancias a la vez, cada una en su puerto UDP y con su propia tarjeta;
- silenciar, desconectar y banear estaciones desde el dashboard;
- escuchar en vivo desde el navegador;
- unir el audio de varias instancias, si se desea;
- enlazar una instancia con la conferencia EchoLink (opcional).

### Crear un reflector

1. Inicia sesión con el botón **Admin** y entra en **Administración →
   Reflectores YSF**.
2. Pulsa **Agregar reflector**, indica al menos el nombre y el puerto UDP, y
   pulsa **Guardar reflector**.
3. Abre ese puerto UDP en el cortafuegos y, si hay NAT, redirígelo en el router.
   El proxy web (Apache o Nginx) no interviene en este tráfico.

Cada instancia necesita un puerto distinto y libre. YSFGateway y otros
reflectores suelen usar el `42000` y siguientes; para ver los ocupados:

```bash
sudo ss -lunp
```

Si el puerto está ocupado, al guardar se muestra un error y no se aplica el cambio.

| Opción | Efecto |
| --- | --- |
| Nombre | Obligatorio, hasta 16 caracteres sin acentos. |
| Descripción | Hasta 14 caracteres sin acentos. |
| Puerto UDP | Entre 1024 y 65535, distinto en cada instancia. |
| Número | Identificador de hasta 5 cifras; `0` lo calcula a partir del nombre. |
| Grupo puente | Las instancias con el mismo grupo comparten el audio. Vacío: sin puente. |
| Tiempo máximo de transmisión | En segundos, hasta 3600; `0` no limita. |
| Exigir indicativos con formato válido | No transmite el audio de indicativos mal formados. |
| Habilitado | Arranca o detiene la instancia sin borrar su configuración. |

Se admiten hasta 20 instancias. **Editar** y **Eliminar** están en la misma
ventana; eliminar una instancia borra también sus reglas de moderación. La
instancia no se registra en los directorios públicos de reflectores.

### Conectar una Pi-Star

El reflector no figura en las listas públicas, así que hay que añadirlo a mano.
En la Pi-Star (por SSH), agrega una línea a `/root/YSFHosts.txt` con el número
de 5 cifras que muestra la tarjeta, el nombre, la descripción, la dirección del
servidor y el puerto:

```text
12345;MIREFLECTOR;Mi reflector;servidor.ejemplo.org;42002;000;
```

```bash
rpi-rw
sudo nano /root/YSFHosts.txt
sudo HostFilesUpdate.sh
sudo systemctl restart ysfgateway.service
```

Después selecciona el reflector en el gestor de enlaces YSF del panel de la
Pi-Star. Si ambos equipos están en la misma red local, puedes usar la IP local
del servidor.

### Tarjeta del dashboard

Cada instancia habilitada tiene una sección **Yaesu System Fusion / C4FM
(Go version)** con su número, descripción, puerto y grupo puente. Las tarjetas
requieren que el monitoreo **YSF** del sitio esté activado. Se actualizan cada
5 segundos y sus conexiones se suman a **CONECTADOS YSF AHORA**.

- **Estaciones conectadas:** indicativo, gateway, IP, tipo («Puente» para
  conexiones desde el propio servidor, «Estación» para las demás) y última
  actividad. Las IP son visibles para quienes puedan ver el dashboard. Una
  estación que deja de responder durante 60 segundos se retira.
- **Últimos escuchados:** hace cuánto, indicativo, destino, gateway, duración y
  pérdida estimada de tramas. Solo es informativo; guarda hasta 100
  transmisiones por instancia, también tras reiniciar.

### Moderación

Con sesión de administrador, la tabla de conectados ofrece estas acciones:

| Acción | Efecto |
| --- | --- |
| 🔇 Mutear / 🔊 Desmutear | La estación sigue conectada y escuchando, pero su audio no se transmite. |
| ✖ Desconectar | La expulsa. Con `0` minutos (por defecto) puede volver enseguida; con hasta 1440 minutos se impide la reconexión durante ese tiempo. |
| ⛔ Banear | Bloquea el indicativo y, si se marca, también la IP, hasta que se quite. |

El desplegable **Moderación**, bajo las tablas, lista los silenciados, baneados
y desconectados temporalmente, y ofrece **Quitar silencio**, **Quitar baneo** y
**Permitir**. El baneo se recupera ahí.

Algunos equipos, como la Pi-Star, vuelven a conectarse solos después de una
desconexión. Para impedirlo, indica minutos de bloqueo o banea la estación.

Los silenciados y baneados se conservan al reiniciar; los bloqueos temporales
no. Una regla sin sufijo (`HC1AAA`) alcanza también a `HC1AAA-ND`. Las reglas
son propias de cada instancia.

Además, el reflector bloquea durante 30 segundos a quien supere el tiempo máximo
de transmisión o inicie 10 transmisiones en 10 segundos.

Desde un perfil remoto también se puede moderar, si el perfil tiene la
contraseña de administrador de ese sitio.

### Puentes entre instancias

Escribe el mismo **Grupo puente** en dos o más instancias (no distingue
mayúsculas). Lo que se transmite en una se oye en las demás, y aparece en sus
últimos escuchados como **vía** la instancia de origen. El canal es único para
todo el grupo: solo transmite una estación a la vez. Cada instancia aplica sus
propias reglas al audio que recibe de las otras.

Este puente solo une instancias del reflector propio de un mismo servidor, no
con YSFReflector, pYSFReflector ni otras redes. Para EchoLink está el
[puente EchoLink ⇄ YSF](#puente-echolink--ysf).

### Puente EchoLink ⇄ YSF

Une la conferencia EchoLink (TheLinkBox) con un reflector propio en ambos
sentidos: lo que se habla en uno se oye en el otro. Es opcional y **solo funciona
con los reflectores YSF propios (Go)**; no puede apuntar a YSFReflector (C++) ni
a pYSFReflector, que no se ven afectados.

#### Requisitos

En el mismo servidor:

- TheLinkBox en marcha, `tlbcmd` disponible y `listen_live_enabled` activado.
- DVSwitch instalado y configurado: `Analog_Bridge`, `MMDVM_Bridge`, y el
  emulador `md380-emu` en marcha.

> **Atención con `md380-emu`:** Ameriboard no comprueba que esté en marcha. Si
> está detenido, el puente dice **activo** pero no pasa audio. Además lo comparten
> el puente y tu DVSwitch: usarlos a la vez podría degradar el audio (no se ha
> probado).

#### Qué ocurre si falta algo

Nada del puente es necesario para el resto de Ameriboard.

| Caso | Reflectores Go | EchoLink | Puente |
| --- | --- | --- | --- |
| Sin TheLinkBox ni DVSwitch | Funcionan | No aplica | No se ofrece |
| TheLinkBox, sin DVSwitch | Funcionan | Funciona, con su escucha en vivo | No se ofrece |
| DVSwitch, sin TheLinkBox (`tlbcmd`) | Funcionan | No aplica | No se ofrece |
| TheLinkBox instalado pero detenido | Funcionan | Detenido | Si está activado, reintenta cada vez más espaciado, hasta 5 minutos |

Si nunca se activa el puente, no se arranca ningún proceso adicional.

#### Activarlo

1. En **Administración → Reflectores YSF**, pulsa **Puente EchoLink aquí** en un
   reflector. Solo puede haber uno a la vez.
2. Espera a que indique **activo**. Se restablece solo al reiniciar el servicio.
3. Para cortarlo, pulsa **Quitar puente EchoLink**.

Ameriboard arranca su propia pareja de `Analog_Bridge` y `MMDVM_Bridge` con
puertos libres, sin modificar la instalación de DVSwitch, de la que solo lee
`gatewayDmrId`, `repeaterID` y `emulatorAddress`.

#### Funcionamiento

- El puente aparece conectado al reflector como la estación **ECHOLINK**.
  Silenciarlo por ese nombre corta EchoLink → YSF; banearlo corta ambos sentidos.
- Las transmisiones hacia YSF salen con el indicativo del `gatewayDmrId` de
  DVSwitch, no con el de quien habla en EchoLink.
- En EchoLink aparece como una estación temporal `AMBL…`, que ocupa una plaza de
  la conferencia mientras el puente está activo.
- Si el reflector tiene **Grupo puente**, las demás instancias del grupo también
  se unen a EchoLink.
- La escucha en vivo de EchoLink en el navegador reproduce ambos sentidos.
- El audio se convierte entre GSM y AMBE, con algo de pérdida y retardo. La
  ganancia es fija.

> **Evita bucles:** no enlaces por otro medio (DVSwitch, AllStar u otra pasarela)
> la misma conferencia EchoLink con ese reflector o su grupo. Ameriboard no
> puede detectar un segundo camino externo.

### Escucha en vivo

El botón **Escuchar en vivo** de cada tarjeta reproduce las transmisiones DN
(V/D modo 2); otros modos, como VW, muestran un aviso. Requiere
`listen_live_enabled` activado y sigue las mismas reglas de acceso que la
[escucha de YSF C++ y pYSF](#escucha-en-vivo-de-ysf-c-y-pysf). No añade ninguna
estación a la tabla de conectados.

### Archivos y problemas frecuentes

En el directorio de estado (por defecto `/var/lib/ameriboard`),
`ysf-reflectors.json` guarda la configuración y la moderación, y
`ysf-reflectors-heard.json` los últimos escuchados. El puente EchoLink guarda su
destino en `echolink-bridge.json` y genera sus configuraciones en
`echolink-bridge/`.

| Síntoma | Qué revisar |
| --- | --- |
| No aparece la tarjeta | Instancia habilitada y monitoreo YSF activado. |
| La tarjeta dice «detenido» | El error de la instancia en Admin y el registro del servicio. |
| La Pi-Star no conecta | Cortafuegos, router, dirección y puerto; que no esté baneada o bloqueada. |
| La Pi-Star rechaza el reflector | Repite la actualización de hosts y reinicia `ysfgateway`. |
| Conecta pero no se le oye | Que no esté silenciada, que el canal esté libre y el formato del indicativo. |
| No aparece **Puente EchoLink aquí** | TheLinkBox con `tlbcmd`, `listen_live_enabled`, y `Analog_Bridge`, su `.ini` y `MMDVM_Bridge` instalados; reinicia Ameriboard tras instalarlos. |
| El puente no llega a **activo** | El error en Admin, que TheLinkBox esté en marcha y el registro del servicio. |
| Puente activo pero sin audio | Que `md380-emu` esté en marcha y que ECHOLINK no esté silenciada. |

```bash
sudo journalctl -u ameriboard.service -f
```

## Sitios remotos y perfiles

Cada instalación puede consultar otras instalaciones Ameriboard por HTTP o HTTPS. Un
administrador crea los perfiles con el nombre, la URL del dashboard remoto y
la contraseña del administrador de ese sitio. Cada perfil puede marcarse como visible para
visitantes; los perfiles ocultos solo aparecen con una sesión de administrador.
Los visitantes pueden consultar libremente los datos de los perfiles visibles.
La visibilidad controla el acceso desde esta instalación: no modifica los
permisos ni la publicación del dashboard en el servidor remoto.

**HTTP no cifra contraseñas, sesiones ni datos**: úsenlo solo en redes de
confianza. Se recomienda HTTPS con certificados válidos para cada servidor.
Las direcciones remotas deben resolver a IP públicas y, con HTTPS, usar
certificados de confianza. No se siguen
redirecciones ni se permite conectar a direcciones privadas o de loopback. El
servicio debe permanecer en loopback o detrás de un proxy confiable que
reemplace `X-Forwarded-Proto`, como los ejemplos incluidos.

En cada instalación, accede a **Administrar sitios** y crea la
contraseña inicial del administrador (entre 8 y 72 bytes). Hazlo inmediatamente:
hasta que exista un administrador, el primer visitante que complete el formulario
podrá crearlo. La contraseña local se guarda como hash; la sesión dura como
máximo ocho horas y la cookie no es persistente.

Después de iniciar sesión, la sección **Configuración principal** permite editar
el título y el subtítulo del dashboard local, así como los títulos de las tablas
DVSwitch y conectados NXDN. Los encabezados de las secciones colapsables
siguen diciendo «DVSwitch» y «NXDN».
El valor anterior predeterminado «Últimos escuchados NXDN» se sustituye por
«Estaciones o gateways conectados NXDN»; los demás títulos personalizados se
conservan.
Los cambios se aplican sin reiniciar el servicio y se guardan en el
directorio de estado de Ameriboard; prevalecen sobre los valores del YAML o del
entorno, sin modificar esos archivos.

En **Modalidades a monitorear** se pueden activar o desactivar YSF (incluidos
pYSF y las tarjetas del reflector propio), NXDN, EchoLink y DVSwitch. La actividad de las modalidades desactivadas
no se consulta ni se muestra. Los avisos de puentes configurados se mantienen
visibles independientemente de las modalidades seleccionadas. Las instalaciones
y perfiles existentes mantienen todas activadas por defecto. El registro
compartido de MMDVM se sigue leyendo para
obtener tráfico YSF cuando YSF está activo, aunque DVSwitch esté desactivado.
La sección del reflector YSF C++ solo se muestra cuando está activo y su registro
está disponible, aunque exista tráfico YSF en MMDVM. La tarjeta superior YSF
incluye también pYSF cuando está activo.

Para añadir un sitio remoto, introduce su URL HTTP o HTTPS y su contraseña de
administrador. Si la URL solo contiene el host, se añade automáticamente
`/ameriboard`; también puedes indicar una ruta personalizada. Obtén esa contraseña del responsable del sitio por un canal
seguro: también permite administrar directamente ese sitio. Las contraseñas
remotas se almacenan en el servidor local para poder consultar sus datos; nunca
se muestran al volver a editar el perfil. Deja el campo vacío al editar para
conservar la contraseña existente.

Para recuperar el acceso, un administrador del servidor puede generar una
contraseña nueva con `sudo -A /usr/bin/ameriboard -generate-credential admin`.
El comando muestra esa contraseña una sola vez e invalida las sesiones
existentes. Al cambiar la contraseña de un sitio deben actualizarse los perfiles
que lo consultan desde otras instalaciones. Los perfiles anteriores que usen
tokens continúan funcionando. Las
credenciales y perfiles se guardan bajo `/var/lib/ameriboard` en archivos
accesibles únicamente al propietario del servicio. No incluya contraseñas en URLs.

Tras iniciar sesión, agregue o edite perfiles en la ventana emergente y elija
su visibilidad. Puede cerrarla con **Cancelar** o la tecla Escape.
Opcionalmente, cada perfil permite definir el título, subtítulo y etiqueta de
su cabecera en este dashboard, además de títulos para las tablas DVSwitch y conectados NXDN. Los
campos vacíos conservan los valores del sitio remoto; el estado del puente y la
última lectura siempre proceden de ese sitio. Al personalizar el subtítulo se
añade la última lectura del sitio. Estos cambios no modifican la configuración
remota.
Cada perfil también permite seleccionar las modalidades que se consultan en
ese sitio. La selección solo puede restringir las modalidades activadas en el
servidor remoto y no modifica su configuración ni detiene las consultas de
otros clientes. Para desactivar modalidades en un perfil, el sitio remoto debe
tener una versión de Ameriboard compatible con esta selección; de lo contrario,
se informa del error sin consultar su telemetría.
Desde el selector del dashboard se puede volver al sitio local en cualquier
momento. Un sitio remoto inaccesible muestra un error solo para ese sitio; no
impide consultar los demás. Cuando una fuente de telemetría remota falla, el
sitio remoto devuelve los datos restantes junto con sus advertencias.
Si una lectura remota tarda más de cinco segundos, el dashboard espera a que
termine antes de iniciar la siguiente, sin cancelar la lectura en curso. El
plazo máximo para recibir la respuesta de telemetría remota es de 30 segundos.
El botón **Refrescar datos** consulta inmediatamente el sitio seleccionado,
además de la actualización automática cada cinco segundos.

## Instalación como servicio

En Linux con systemd, Node.js, npm y Go, desde el código fuente:

```bash
bash install.sh
```

Ejecútelo como root o con sudo y un programa `SUDO_ASKPASS` configurado.
El instalador compila Angular y Go, instala el binario en `/usr/bin/ameriboard`
y habilita y reinicia `ameriboard.service`. En la primera instalación crea
`/etc/ameriboard/ameriboard.yaml`, migrando la configuración del archivo
`ameriboard.env` si existe. Prefiere el puerto configurado (8087 por defecto);
si está ocupado, selecciona un puerto libre y lo guarda en el YAML. El YAML
existente se conserva en instalaciones posteriores.
El servicio se ejecuta como root, como el de Amerimon, para poder leer los logs
configurados. Compruebe que los directorios de logs existan. Para cambiar el
puerto o los textos, edite el YAML y reinicie el servicio. Después de la
instalación no se elige otro puerto automáticamente: si está ocupado, el
servicio informa del error para que lo resuelva el administrador.

```bash
sudo systemctl restart ameriboard.service
sudo systemctl status ameriboard.service
sudo journalctl -u ameriboard.service -b
```

Para seguir las acciones de EchoLink durante una prueba:

```bash
sudo journalctl -u ameriboard.service -f
```

### Proxy inverso

El instalador detecta Apache o Nginx y configura el proxy automáticamente:
Apache en todos los sitios; Nginx en el servidor HTTP predeterminado cuando
puede identificarse sin ambigüedad. Valida la configuración antes de recargarla
y revierte los archivos gestionados si falla. Si ambos servidores están
instalados o activos y no hay uno preferente, seleccione explícitamente con
`AMERIBOARD_PROXY=apache bash install.sh` o `AMERIBOARD_PROXY=nginx bash install.sh`.
Use `AMERIBOARD_PROXY=none` para omitir el proxy.

El proxy utiliza `/run/ameriboard/proxy.sock`, independiente del puerto TCP:
tras cambiar `listen_addr` y reiniciar Ameriboard no es necesario modificar ni
recargar el proxy. La configuración automática requiere
`base_path: /ameriboard`. La regla `/ameriboard/ws` está reservada para un
WebSocket futuro; Ameriboard todavía no implementa ese endpoint.

## Distribución

Con GoReleaser v2, Go, Node.js y npm instalados, `goreleaser release --snapshot
--clean` genera paquetes `.deb`, archivos `.tar.gz` y `checksums.txt` para
Linux amd64 y arm64 en `dist/`. GoReleaser instala las dependencias bloqueadas
de npm y recompila Angular antes de generar los binarios.

Tras configurar el repositorio Debian en el equipo de destino, instale con
`sudo apt install ameriboard`. El paquete conserva el YAML y el archivo de
entorno existentes, inicia el servicio con systemd y procura configurar el
proxy como el instalador desde fuente. Si la selección automática del proxy
falla, se informa un aviso y puede ejecutarse
`sudo AMERIBOARD_PROXY=apache /usr/lib/ameriboard/configure-proxy.sh`
(o `nginx`/`none`) después de resolver el conflicto.

