# DVSwitch Server: puente bidireccional YSF, dos DMR y NXDN

> **Documento de diseño y plantilla, no configuración lista para producción.** Los identificadores, destinos, credenciales y versiones no fueron proporcionados. No se debe activar un puente de radio sin autorización de los administradores de las redes implicadas.

## Objetivo

Cualquiera de las cuatro redes puede iniciar una transmisión. El servidor debe distribuirla a las otras tres redes, con arbitraje de PTT para impedir transmisiones simultáneas y bucles.

Flujo lógico:

```text
YSF <----> concentrador de conferencia <----> DMR A
                         |
                         +------------------------> DMR B (bidireccional)
                         |
                         +------------------------> NXDN C (bidireccional)
```

**Sentido previsto:** cualquiera de las cuatro redes hacia las otras tres. La prevención de bucles y el arbitraje de PTT son requisitos obligatorios. Si los dos destinos DMR pertenecen a la misma red, confirme con el administrador si permite retransmitir hacia ambos TG.

## Qué significa «instancia» en este documento

**Una instancia es una ejecución independiente de `MMDVM_Bridge`, no necesariamente una copia del programa.** Para que la separación sea clara, en este diseño cada instancia tiene **un directorio de configuración con nombre distinto**, **un servicio `systemd` propio**, **puertos UDP exclusivos** y **una conexión de red independiente**. Las cuatro instancias pueden utilizar el **mismo ejecutable** `/opt/MMDVM_Bridge/MMDVM_Bridge`.

### Organización propuesta de directorios

```text
/etc/dvswitch/
├── YSF/
│   ├── MMDVM_Bridge.ini
│   └── DVSwitch.ini
├── DMR1/
│   ├── MMDVM_Bridge.ini
│   └── DVSwitch.ini
├── DMR2/
│   ├── MMDVM_Bridge.ini
│   └── DVSwitch.ini
└── NXDN/
    ├── MMDVM_Bridge.ini
    └── DVSwitch.ini
```

Estos son **nombres de ejemplo elegidos para el proyecto**, no directorios que DVSwitch cree automáticamente. Si cada ruta requiere `Analog_Bridge`, su configuración `Analog_Bridge.ini` también debe mantenerse separada y tener su servicio propio. El concentrador antibucles es **otro componente**, no una quinta instancia de `MMDVM_Bridge`.

### Servicios separados

```text
mmdvm-ysf.service    -> /etc/dvswitch/YSF/MMDVM_Bridge.ini
mmdvm-dmr1.service   -> /etc/dvswitch/DMR1/MMDVM_Bridge.ini
mmdvm-dmr2.service   -> /etc/dvswitch/DMR2/MMDVM_Bridge.ini
mmdvm-nxdn.service   -> /etc/dvswitch/NXDN/MMDVM_Bridge.ini
```

Cada servicio debe arrancar el ejecutable común **indicando explícitamente el archivo INI de su instancia** y asociando el `DVSwitch.ini` correcto según la versión instalada. No basta con crear los directorios: también hay que configurar la unidad `systemd`, los puertos y las variables de entorno necesarias.

**Ejemplo ilustrativo de `ExecStart` (no es una unidad completa):**

```ini
ExecStart=/opt/MMDVM_Bridge/MMDVM_Bridge /etc/dvswitch/DMR1/MMDVM_Bridge.ini
```

Para `DVSwitch.ini`, verificar el mecanismo de selección soportado por la versión instalada antes de escribir el `Environment=` del servicio. Nunca arrancar dos instancias con los mismos puertos locales de escucha.

**Ventaja:** se puede reiniciar DMR2 sin reiniciar YSF, DMR1 o NXDN. **Precaución:** separar instancias no evita por sí mismo los loops; eso corresponde al concentrador bidireccional con control de PTT y antirretorno descrito más abajo.

## Inventario de parámetros a completar

| Parámetro | Ejemplo simbólico | Valor real |
|---|---|---|
| Indicativo | `N0CALL` | Pendiente |
| Reflector YSF | `YSF_ORIGEN` | Pendiente |
| Dirección/puerto YSF | `YSF_HOST:YSF_PORT` | Pendiente |
| DMR A | `DMR_A_HOST:DMR_A_PORT`, `TG_A` | Pendiente |
| DMR B | `DMR_B_HOST:DMR_B_PORT`, `TG_B` | Pendiente |
| NXDN C | `NXDN_C_HOST:NXDN_C_PORT`, `TG_C` | Pendiente |
| DMR ID / NXDN ID | `DMR_ID`, `NXDN_ID` | Pendiente |
| Contraseñas de red | No guardar en el documento | Pendiente |
| Vocoder y modo YSF | `YSFN` o `YSFW` | Pendiente |

## Arquitectura propuesta

No se debe suponer que una única instancia de `MMDVM_Bridge` puede configurar **dos conexiones DMR independientes** y distribuir a tres salidas sin componentes adicionales. La propuesta es:

1. Una instancia de recepción **YSF**, asociada al reflector elegido.
2. Un **concentrador bidireccional de conferencia** que acepte audio de cualquiera de las cuatro rutas y lo entregue solo a las otras tres, con exclusión de origen, control de PTT y fin de transmisión.
3. Una instancia de salida `MMDVM_Bridge` para **DMR A**.
4. Otra instancia de salida `MMDVM_Bridge` para **DMR B**.
5. Una instancia de salida `MMDVM_Bridge` y, según la red, `NXDNGateway`, para **NXDN C**.
6. `Analog_Bridge` y un vocoder/transcodificador compatible en las rutas que lo requieran. **No asumir que YSF Wide, YSF Narrow, DMR y NXDN son intercambiables sin transcodificación.**

La distribución **cualquiera a las otras tres** es una pieza que debe implementarse o verificarse; no está resuelta únicamente asignando tres `txPort` a una clave INI. Para una instalación real, definir un componente de distribución compatible con el formato y versión instalados.

## Plantillas de configuración por instancia

Estas secciones son **plantillas de campos** y no archivos INI completos: deben integrarse con los archivos de ejemplo de la versión instalada, conservando las demás secciones obligatorias.

### Entrada YSF: `MMDVM_Bridge.ini`

```ini
[General]
Callsign=N0CALL

[System Fusion]
Enable=1

[System Fusion Network]
Enable=1
GatewayAddress=YSF_HOST
GatewayPort=YSF_PORT
```

**Atención:** revisar en el `MMDVM_Bridge.ini` instalado los nombres exactos de los parámetros, los puertos locales y el mecanismo de conexión al reflector. El ejemplo no establece por sí solo la conexión completa.

### DMR A: `MMDVM_Bridge.ini`

```ini
[General]
Callsign=N0CALL
Id=DMR_ID_A

[DMR]
Enable=1

[DMR Network]
Enable=1
Address=DMR_A_HOST
Port=DMR_A_PORT
Password=DMR_A_PASSWORD
```

En su `DVSwitch.ini` y, si se utiliza, `Analog_Bridge.ini`, asignar puertos UDP **únicos** para DMR A y configurar el TG `TG_A`, slot y color code requeridos por la red.

### DMR B: `MMDVM_Bridge.ini`

```ini
[General]
Callsign=N0CALL
Id=DMR_ID_B

[DMR]
Enable=1

[DMR Network]
Enable=1
Address=DMR_B_HOST
Port=DMR_B_PORT
Password=DMR_B_PASSWORD
```

DMR B debe tener **su propia instancia, archivo de configuración, puertos y servicio**, sin compartir puertos de escucha con DMR A. Configurar `TG_B` según la red de destino.

### NXDN C: `MMDVM_Bridge.ini`

```ini
[General]
Callsign=N0CALL

[NXDN]
Enable=1

[NXDN Network]
Enable=1
```

La dirección del reflector, ID y TG de NXDN se establecen según el protocolo y el `NXDNGateway.ini` de la instalación. No se inventan aquí claves o puertos para un gateway no identificado.

## Mapeo de audio y puertos

Una asignación **propuesta**, a validar contra puertos ya ocupados:

| Ruta | Puertos locales reservados como ejemplo | TG de salida |
|---|---|---|
| YSF entrada | 35100/35103 | Reflector YSF |
| DMR A | 31100/31103 | `TG_A` |
| DMR B | 31200/31203 | `TG_B` |
| NXDN C | 33100/33103 | `TG_C` |

En `DVSwitch.ini`, los campos `txPort` y `rxPort` se interpretan desde el punto de vista de `MMDVM_Bridge`; en el extremo conectado se invierten. Ejemplo **solo de una ruta DMR**:

```ini
; DVSwitch.ini, instancia DMR A
[DMR]
Address=127.0.0.1
TXPort=31100
RXPort=31103
Slot=2
ExportTG=TG_A
```

```ini
; Analog_Bridge.ini, instancia DMR A (si se usa audio USRP)
[AMBE_AUDIO]
address=127.0.0.1
txPort=31103
rxPort=31100
ambeMode=DMR
gatewayDmrId=DMR_ID_A
txTg=TG_A
txTs=2
colorCode=1
```

Repetir con los puertos exclusivos de DMR B y NXDN C, adaptando `ambeMode`, identidades y mapeos al modo. Los valores `TG_A`, `DMR_ID_A`, etc. son marcadores: **reemplazarlos antes de iniciar**.

## Servicio y despliegue

1. Hacer copia de seguridad de `/opt/MMDVM_Bridge/`, `/opt/Analog_Bridge/`, `/etc/dvswitch/` y los servicios existentes.
2. Comprobar versiones de DVSwitch y ejemplos INI incluidos.
3. Crear cuatro instancias aisladas, cada una con sus archivos y puertos únicos. No sobrescribir la instancia en funcionamiento.
4. Validar primero YSF -> DMR A; después YSF -> DMR B; después YSF -> NXDN C.
5. Integrar el concentrador bidireccional, excluyendo el origen de cada transmisión y bloqueando retransmisiones que reingresen por otra red.
6. Verificar identificadores, TG, codecs, permisos de interconexión, PTT, timeouts y ausencia de loops.
7. Activar servicios `systemd` únicamente después de pruebas aisladas.

Comandos útiles de **inspección, sin cambios**:

```bash
systemctl list-units --type=service --all | grep -Ei 'mmdvm|analog|ysf|nxdn'
ss -lunp
find /opt/MMDVM_Bridge /opt/Analog_Bridge /etc/dvswitch -maxdepth 2 -name '*.ini' 2>/dev/null
```

## Validación funcional

- [ ] El origen entra al reflector YSF correcto.
- [ ] El servidor recibe la señal y detecta inicio/fin de PTT.
- [ ] El mismo audio sale por DMR A, TG A.
- [ ] El mismo audio sale por DMR B, TG B.
- [ ] El mismo audio sale por NXDN C, TG C.
- [ ] No hay realimentación entre destinos ni retransmisiones infinitas.
- [ ] Las tres salidas mantienen identificación y permisos válidos.
- [ ] Se confirma la calidad de audio para YSF Narrow/Wide.

## Estado del ejemplo

**Diseño bidireccional documentado, configuración no lista para ejecutar.** Falta conocer versión de DVSwitch, reflector YSF, las dos redes/TG DMR, el destino NXDN y el componente de distribución 1 a 3. Dar archivos completos sin esos datos implicaría inventar parámetros operativos.

## Referencias

- [Wiki DVSwitch.ini, proyecto DVSwitch](https://dvswitch.groups.io/g/main/wiki/5954)
- [Repositorio DVSwitch MMDVM_Bridge](https://github.com/DVSwitch/MMDVM_Bridge)
- [Ejemplo de múltiples instancias DVSwitch](https://github.com/hardenedpenguin/dvswitch_instance)
- [Referencia de Analog_Bridge y puertos cruzados](https://dmrhub.net/docs/external/analog-bridge/)

## Matriz de encaminamiento bidireccional

| Entrada activa | Destinos que deben recibir | No reenviar a |
|---|---|---|
| YSF | DMR A, DMR B, NXDN C | YSF |
| DMR A | YSF, DMR B, NXDN C | DMR A |
| DMR B | YSF, DMR A, NXDN C | DMR B |
| NXDN C | YSF, DMR A, DMR B | NXDN C |

### Reglas del concentrador (especificación funcional, no sintaxis DVSwitch)

1. **Libre:** esperar el primer inicio de transmisión (PTT) válido de cualquiera de las cuatro entradas.
2. **Ocupado:** reservar la conferencia para ese origen hasta el fin de transmisión o timeout.
3. **Difusión:** enviar el flujo únicamente a las otras tres salidas, con las identidades y TG apropiados.
4. **Colisión:** no mezclar una segunda transmisión entrante con la primera; aplicar política de bloqueo o cola explícita.
5. **Antibucle:** descartar el audio que vuelve desde una red a la que el concentrador lo acaba de retransmitir. Una simple exclusión de la interfaz de origen no basta si las redes están enlazadas externamente.
6. **Liberación:** enviar fin de PTT a las tres salidas, limpiar estado y respetar un pequeño intervalo de guarda configurable.
7. **Supervisión:** registrar origen, TG, ID, inicio/fin, destino, pérdida de paquetes y motivo de bloqueo.

### Pseudoconfiguración del concentrador

**IMPORTANTE: el siguiente YAML describe el comportamiento esperado; NO es un archivo admitido directamente por DVSwitch.**

```yaml
conference:
  name: YSF_DMR_A_DMR_B_NXDN_C
  direction: bidirectional
  policy: single_active_talker
  inputs: [YSF, DMR_A, DMR_B, NXDN_C]
  route_to: all_except_origin
  reject_reentrant_audio: true
  map_talkgroups:
    DMR_A: TG_A
    DMR_B: TG_B
    NXDN_C: TG_C
  require_ptt_start_end: true
  transcoding: verify_for_YSF_mode
```

### Limitación de implementación

La wiki oficial muestra un puente directo **DMR ↔ YSF Narrow** con puertos cruzados, pero eso **no equivale** a una conferencia bidireccional de cuatro redes y dos conexiones DMR independientes. Antes de crear un conjunto de INI operativo es necesario elegir y verificar el concentrador (por ejemplo, un servicio de conferencia compatible con TLV o USRP), su política antibucles y la disponibilidad de vocoder.

Referencia adicional: [Puente DMR a YSF Narrow, wiki DVSwitch](https://dvswitch.groups.io/g/main/wiki/6097).

## Requisito obligatorio: operación sin loops

**La topología bidireccional solo se acepta si supera pruebas antirretorno.** No basta con conectar pares de puertos UDP en círculo. En lugar de puentes todos-con-todos, usar cuatro enlaces radiales hacia **un solo concentrador con estado**. Este concentrador debe ser el único punto que decide a qué redes se transmite.

### Reglas de seguridad del encaminamiento

- Mantener `active_source` y un identificador único de sesión por transmisión.
- Al recibir el primer PTT válido, bloquear la sesión para ese origen; entregar audio a los otros tres destinos.
- **Nunca** reinyectar el flujo a la misma interfaz que lo originó.
- Mientras haya sesión activa, **no aceptar** como nuevo origen audio que aparezca en cualquiera de los tres destinos, incluso si el audio vuelve con un ID o indicativo cambiado.
- No confiar exclusivamente en el ID DMR/NXDN/YSF como huella antirretorno: los gateways pueden traducir identidades.
- Al terminar el PTT, aplicar tiempo de guarda configurable para absorber paquetes tardíos y evitar que un eco retrasado inicie otra sesión.
- Añadir watchdog de duración máxima y liberación forzada ante pérdida de fin de transmisión.
- Si las redes de destino tienen puentes externos entre sí, la prevención local **no garantiza** ausencia de bucles globales: se debe auditar esas interconexiones, aislarlas o coordinar políticas antirretorno con sus administradores.
- Deshabilitar cualquier ruta directa paralela entre dos de las cuatro redes que vuelva a introducir audio al concentrador.

### Prueba mínima de aceptación

1. Transmitir 5 segundos desde YSF: verificar una sola transmisión en DMR A, DMR B y NXDN C; ningún eco al terminar.
2. Repetir desde DMR A, DMR B y NXDN C, una red por vez.
3. Simular audio entrante en otra red mientras el origen está activo: debe ser ignorado para retransmisión, sin cortar la sesión actual.
4. Simular un PTT que no finaliza: watchdog debe liberar el estado.
5. Comprobar retorno retardado y puentes externos; si se detecta realimentación, **no habilitar** el puente completo.

**Estado:** reglas funcionales propuestas, no se afirma que estén implementadas por los archivos INI de ejemplo. Debe verificarse el concentrador concreto antes de desplegar.

## Ejemplo completo de despliegue de una instancia: DMR1

Este ejemplo reúne **directorio, configuración de red DMR, enlace TLV, conversión a USRP y servicios systemd** para una ruta DMR bidireccional. Se basa en la distribución DVSwitch Bookworm; verificar las opciones con la versión instalada. **No constituye todavía la conferencia de cuatro redes**: el concentrador USRP con antibucles se debe implementar aparte.

### Suposiciones de laboratorio

- Indicativo: `N0CALL` (reemplazar).
- ID DMR de ejemplo: `1234567`; ID de hotspot: `123456701` (reemplazar por IDs autorizados).
- Master DMR: `dmr.example.invalid` (dirección deliberadamente no funcional).
- Puerto de master: `62031` (verificar con el proveedor).
- TG de ejemplo: `3100`, slot 2, color code 1 (reemplazar según la red).
- Puertos locales: DMR master `62042`, TLV `31100/31103`, USRP `32011/32012`.
- `Analog_Bridge` usa `md380-emu` en `127.0.0.1:2470`; requiere que el emulador esté instalado y funcionando.
- El concentrador escucharía USRP en `32012` y enviaría USRP a `32011`. **Estos dos extremos son un contrato propuesto, no una configuración implementada del concentrador.**

### Directorio

```text
/etc/dvswitch/DMR1/
  MMDVM_Bridge.ini
  DVSwitch.ini
  Analog_Bridge.ini
/etc/systemd/system/
  mmdvm-dmr1.service
  analog-dmr1.service
```

Crear el directorio y partir de los ejemplos de la instalación, sin alterar los originales:

```bash
sudo install -d -m 750 /etc/dvswitch/DMR1
sudo cp /opt/MMDVM_Bridge/MMDVM_Bridge.ini /etc/dvswitch/DMR1/
sudo cp /opt/MMDVM_Bridge/DVSwitch.ini /etc/dvswitch/DMR1/
sudo cp /opt/Analog_Bridge/Analog_Bridge.ini /etc/dvswitch/DMR1/
```

**Importante:** los bloques siguientes muestran la configuración completa de las **secciones relevantes** para esta instancia. Mantener las demás secciones de los archivos originales y deshabilitar los modos no utilizados. Esto evita omitir parámetros que cambian entre versiones.

### 1. `/etc/dvswitch/DMR1/MMDVM_Bridge.ini`

```ini
[General]
Callsign=N0CALL
Id=123456701
Timeout=180
Duplex=0

[DMR]
Enable=1
ColorCode=1
EmbeddedLCOnly=1
DumpTAData=0

[DMR Network]
Enable=1
Address=dmr.example.invalid
Port=62031
Jitter=360
Local=62042
Password=REEMPLAZAR_CON_CLAVE_REAL
Slot1=0
Slot2=1
Debug=0
```

Desactivar las demás secciones de modo y red (`Enable=0`) en la plantilla original. Para un TG estático, la forma de suscripción depende del master; **no asumir** que `Options=TS2=3100;` funciona en todas las redes. Si el master lo admite, configurar el TG `3100` según sus instrucciones.

### 2. `/etc/dvswitch/DMR1/DVSwitch.ini`

```ini
[DMR]
Address=127.0.0.1
TXPort=31100
RXPort=31103
Slot=2
ExportTG=3100
TalkerAlias=N0CALL via DVSwitch
```

Mantener las demás secciones de la plantilla original sin conectarlas a servicios adicionales. `TXPort=31100` entrega TLV a `Analog_Bridge`; `RXPort=31103` recibe TLV desde él.

### 3. `/etc/dvswitch/DMR1/Analog_Bridge.ini`

```ini
[GENERAL]
logLevel=2
exportMetadata=true
transferRootDir=/tmp
subscriberFile=/var/lib/dvswitch/subscriber_ids.csv
decoderFallBack=true
useEmulator=true
emulatorAddress=127.0.0.1:2470
pcmPort=2222

[AMBE_AUDIO]
address=127.0.0.1
txPort=31103
rxPort=31100
ambeMode=DMR
minTxTimeMS=2500
gatewayDmrId=1234567
repeaterID=123456701
txTg=3100
txTs=2
colorCode=1

[USRP]
address=127.0.0.1
txPort=32012
rxPort=32011
usrpAudio=AUDIO_UNITY
usrpGain=1.10
usrpAGC=-20,10,100
tlvAudio=AUDIO_UNITY
tlvGain=0.35

[MACROS]

[DV3000]
address=127.0.0.1
rxPort=2460
```

Si la plantilla contiene `include = dvsm.macro`, quitarlo **solo si el archivo incluido no existe o no se utiliza**. `useEmulator=true` requiere un emulador compatible y disponible. El puerto `pcmPort=2222` debe cambiarse si se ejecutan otras instancias que lo utilicen; lo mismo aplica a cualquier puerto adicional de la plantilla. El puerto `32012` es salida de audio hacia el concentrador; `32011` es entrada de audio desde el concentrador. La dirección es **bidireccional**, pero no se debe conectar `32012` directamente a `32011`.

### 4. `/etc/systemd/system/mmdvm-dmr1.service`

```ini
[Unit]
Description=DVSwitch MMDVM Bridge DMR1
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/MMDVM_Bridge
Environment=DVSWITCH=/etc/dvswitch/DMR1/DVSwitch.ini
ExecStart=/opt/MMDVM_Bridge/MMDVM_Bridge /etc/dvswitch/DMR1/MMDVM_Bridge.ini
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

La variable `DVSWITCH` está documentada en archivos de ejemplo; confirmar que **la versión instalada** la utiliza antes de habilitar el servicio. Comprobar también la ruta real del ejecutable.

### 5. `/etc/systemd/system/analog-dmr1.service`

```ini
[Unit]
Description=DVSwitch Analog Bridge DMR1
Wants=network-online.target
After=network-online.target mmdvm-dmr1.service

[Service]
Type=simple
WorkingDirectory=/opt/Analog_Bridge
ExecStart=/opt/Analog_Bridge/Analog_Bridge /etc/dvswitch/DMR1/Analog_Bridge.ini
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

Revisar nombres y permisos de binarios en la máquina real. No iniciar estos servicios contra redes reales hasta reemplazar identificadores, clave, master, TG y comprobar disponibilidad de puertos, emulador y concentrador antibucles.

### 6. Inspección y arranque controlado

```bash
# Solo inspección:
ls -l /opt/MMDVM_Bridge/MMDVM_Bridge /opt/Analog_Bridge/Analog_Bridge
ss -lunp | grep -E ':(62042|31100|31103|32011|32012|2470)\b'

# Después de completar la configuración y verificar las rutas:
sudo systemctl daemon-reload
sudo systemctl enable --now mmdvm-dmr1.service analog-dmr1.service
sudo systemctl status mmdvm-dmr1.service analog-dmr1.service
journalctl -u mmdvm-dmr1.service -u analog-dmr1.service -n 80 --no-pager
```

### 7. Condiciones para integrar DMR1 en la conferencia sin loops

1. El concentrador recibe desde DMR1 en UDP `32012` y transmite hacia DMR1 en UDP `32011`.
2. Cada transmisión que se origine en DMR1 se envía solo a YSF, DMR2 y NXDN.
3. Las retransmisiones que regresen por YSF, DMR2 o NXDN durante esa sesión se descartan.
4. El concentrador debe gestionar fin de PTT, bloqueo de origen, watchdog y tiempo de guarda.
5. Si DMR1 y DMR2 están conectados por otro puente externo, esa ruta se debe auditar y, si hace falta, deshabilitar antes de habilitar la conferencia.

**Pendiente para un sistema operativo completo:** configuración real del concentrador bidireccional, configuración del emulador/vocoder, y datos del master. No se puede garantizar ausencia de loops solamente con estos tres INI y dos servicios.

### Fuentes del ejemplo

- [Archivos oficiales de MMDVM_Bridge, rama Bookworm](https://github.com/DVSwitch/MMDVM_Bridge/tree/bookworm/opt/MMDVM_Bridge)
- [Unidad systemd oficial de MMDVM_Bridge](https://github.com/DVSwitch/MMDVM_Bridge/blob/bookworm/lib/systemd/system/mmdvm_bridge.service)
- [Analog_Bridge.ini oficial](https://github.com/DVSwitch/Analog_Bridge/blob/bookworm/opt/Analog_Bridge/Analog_Bridge.ini)
- [Guía de configuración DMR de DMRHub](https://dmrhub.net/docs/external/mmdvm-bridge/)
