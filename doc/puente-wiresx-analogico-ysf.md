# Puente por audio entre un room WiRES-X y el reflector YSF propio (Go)

Guía para unir un room de WiRES-X con una instancia del reflector YSF de Ameriboard, usando un
nodo WiRES-X real (HRI-200) en modo analógico y una interfaz USB de radio en el lugar del
transceptor FM. No interviene RF y no se modifica ni se suplanta nada de WiRES-X.

> **Estado:** procedimiento propuesto, **sin probar de extremo a extremo**. Los datos del HRI-200
> salen de su manual oficial. Lo marcado con ⚠️ debe verificarse en tu equipo.

## Índice

1. [Cómo funciona](#1-cómo-funciona)
2. [Requisitos](#2-requisitos)
3. [El cable](#3-el-cable)
4. [Configurar WiRES-X y el HRI-200](#4-configurar-wires-x-y-el-hri-200)
5. [Probar el cable sin la interfaz](#5-probar-el-cable-sin-la-interfaz)
6. [AllStar: nodo de la interfaz y nodo USRP](#6-allstar-nodo-de-la-interfaz-y-nodo-usrp)
7. [DVSwitch: segunda instancia hacia el reflector](#7-dvswitch-segunda-instancia-hacia-el-reflector)
8. [Pruebas y ajuste de niveles](#8-pruebas-y-ajuste-de-niveles)
9. [Problemas frecuentes](#9-problemas-frecuentes)
10. [Operación y limitaciones](#10-operación-y-limitaciones)
11. [Volver atrás](#11-volver-atrás)

## 1. Cómo funciona

```text
Room WiRES-X
    │ Internet
PC con WIRES-X ── USB ── HRI-200 (RADIO 1)
                             │ cable CT-175 (audio, PTT, SQL, tierra)
                         Interfaz USB de radio (ARIUSB u otra)
                             │ USB
                         Nodo privado 1990  (SimpleUSB)
                             │ enlace AllStar
                         Nodo privado 1991  (USRP)
                             │ UDP 34012 / 32012
                         Analog_Bridge (instancia "wx")
                             │ UDP 35113 / 35110
                         MMDVM_Bridge (instancia "wx")
                             │ protocolo YSF, UDP 42002
                         Reflector YSF propio (instancia de prueba)
```

Los números de nodo y puertos son ejemplos. Comprueba que estén libres:

```bash
sudo ss -lunp | grep -E ':(32012|34012|35110|35113|3210)\b'   # sin salida = libres
grep -nE '^\[199[01]\]' /etc/asterisk/rpt.conf /etc/asterisk/simpleusb.conf
```

## 2. Requisitos

| Elemento | Detalle |
|---|---|
| Nodo WiRES-X | PC con WIRES-X y HRI-200, ya registrado |
| Room | Debe ser **Open**. Según el manual, a un room *Closed* solo entran nodos digitales registrados, y *Open (Digital)* solo admite nodos digitales |
| Interfaz | URI, ARIUSB, RIM o CM108 modificada, compatible con `chan_simpleusb` |
| Cable | CT-175 (10 pines a 6 pines), el que hoy va al transceptor FM |
| Servidor | AllStar (Asterisk con `app_rpt`) y DVSwitch |
| Reflector | Instancia creada y activa en Ameriboard → Admin |
| Herramientas | Multímetro, soldador y conector mini-DIN de 6 pines |

La interfaz debe estar físicamente junto al HRI-200. Si el servidor está en otro sitio, pon allí una
Raspberry Pi con AllStar para el nodo 1990 y deja el 1991 y DVSwitch en el servidor. En ese caso, la
sección `[nodes]` de cada equipo debe apuntar a la IP del otro (preferiblemente por VPN).

## 3. El cable

### 3.1 Datos eléctricos del HRI-200 (manual oficial)

| Señal | Valor |
|---|---|
| PTT (salida) y SQL (entrada) | DC **+3,3 V**, tierra negativa |
| Audio recibido (entrada, RADIO 1) | 100 mVrms a 10 kΩ |
| Audio transmitido (salida, RADIO 1) | 100 mVrms a 600 Ω |
| SQL Active | por defecto **High**: alto = hay señal |
| PTT Active | por defecto **Low**: bajo = transmitiendo |

⚠️ **No apliques 5 V ni más a la entrada SQL.**

### 3.2 Extremo de 6 pines del CT-175

El conector de 10 pines va en **RADIO 1** del HRI-200. El de 6 pines es el que entraba al
transceptor, así que la interfaz tiene que comportarse como si fuera esa radio.

⚠️ Esta es la asignación habitual del conector DATA mini-DIN de 6 pines. **No se verificó contra un
documento** para esta guía: confírmala en el manual de tu transceptor FM (sección del conector
DATA) y mide continuidad antes de soldar.

| Pin | Nombre visto desde la radio | En este puente | Va a la interfaz |
|---|---|---|---|
| 1 | DATA IN | El HRI entrega el audio del room | Entrada de audio (RX) |
| 2 | GND | Tierra | GND |
| 3 | PTT | El HRI avisa que hay audio del room | Entrada **COS** |
| 4 | RX 9600 | No se usa | — |
| 5 | RX 1200 | Audio hacia el room | Salida de audio (TX) |
| 6 | SQL | Avisa al HRI que hay audio entrando | Salida **PTT** |

La clave es el cruce: **PTT de un lado va al detector de señal del otro**.

Los pines del lado de la interfaz dependen del modelo. Anótalos de su manual antes de soldar:

| Señal de la interfaz | Pin o color |
|---|---|
| GND | |
| Audio RX (entrada) | |
| Audio TX (salida) | |
| COS (entrada) | |
| PTT (salida) | |

Errores habituales al soldar:

- La numeración del mini-DIN se ve **en espejo** según se mire el enchufe o el lado de soldadura.
- Los colores de los cables prefabricados no son estándar: identifica cada uno con el multímetro.
- La malla debe quedar unida a GND en ambos extremos.

### 3.3 Polaridad del SQL: la causa más probable de un cable que "no funciona"

La salida PTT de una interfaz tipo CM108 suele ser de **colector abierto**: al activarse tira la línea
a masa y en reposo la deja suelta. El HRI-200 viene esperando lo contrario (alto = señal).

1. ⚠️ Confirma en el manual de tu interfaz cómo es su salida PTT.
2. Si tira a masa, pon **SQL Active = Low** en WIRES-X.
3. Con el SQL conectado y en reposo, mide el pin 6 contra GND. Debe haber cerca de 3,3 V.
4. Si la lectura flota o es cercana a 0 V en reposo, hace falta una resistencia *pull-up* (10 kΩ) a
   una fuente de 3,3 V con tierra común.

## 4. Configurar WiRES-X y el HRI-200

En la configuración de operación:

| Ajuste | Valor |
|---|---|
| Voice CH → Transceiver | **Analog (RX:FM - TX:FM)** |
| Analog SQL | **NoTone** |
| Frequency | La que publique tu nodo; ya no saldrá por RF, indícalo en el comentario |

En **HRI-200 setup → CH.1**:

| Ajuste | Valor inicial |
|---|---|
| SQL Active | Low (ver 3.3) |
| PTT Active | Low (por defecto) |
| RXin Select | RX12 (por defecto) |
| RX12 Input | High (por defecto) |
| De-emphasis, Pre-emphasis, RX Filter, Tx Filter, MIC BOOST, Audio Mute SW | Sin marcar |

En **View → Audio adjustment → Settings → Preset Volume** elige **conventional transceiver**.

Anota los valores actuales antes de cambiarlos, para poder volver al transceptor.

## 5. Probar el cable sin la interfaz

Con solo el CT-175 conectado al HRI-200 y el extremo de 6 pines libre:

1. **Entrada SQL:** une por un momento el pin 6 con el pin 2. Con SQL Active = Low, el indicador
   **LOCAL** debe encenderse, y apagarse al retirar el puente. Si funciona al revés, cambia SQL Active.
2. **Salida PTT:** mide el pin 3 contra GND mientras alguien habla en el room. Debe pasar de unos
   3,3 V a cerca de 0 V, y **ON-AIR** debe encenderse.
3. **Audio de salida:** durante esa transmisión, escucha el pin 1 con un amplificador de audio o mide
   en AC: debe haber señal (del orden de 0,1 V).

Si estas tres pruebas pasan, el HRI-200 y el CT-175 están bien y cualquier fallo posterior está en la
interfaz, su cable o su configuración.

## 6. AllStar: nodo de la interfaz y nodo USRP

⚠️ Reiniciar Asterisk corta temporalmente tus otros nodos AllStar.

Haz copias de seguridad:

```bash
cd /etc/asterisk
for f in rpt.conf simpleusb.conf modules.conf; do sudo cp "$f" "$f.antes-wx"; done
lsusb | grep -i -E 'c-media|0d8c'    # la interfaz debe aparecer
```

En `modules.conf`, cambia `noload` por `load` para USRP:

```ini
load => chan_usrp.so
```

En `simpleusb.conf`:

```ini
[1990](node-main)
devstr =
carrierfrom = usbinvert      ; si el COS queda al revés, usar usb
ctcssfrom = no
rxboost = no                 ; yes si el audio del room llega muy bajo
deemphasis = no
preemphasis = no
plfilter = no
invertptt = no
rxmixerset = 500
txmixaset = 200              ; empezar bajo
txmixbset = 200
```

Si hay más de una interfaz USB, asigna el dispositivo correcto con `simpleusb-tune-menu`.

En `rpt.conf`:

```ini
[1990](node-main)
rxchannel = SimpleUSB/1990
duplex = 0
telemdefault = 0
nounkeyct = 1
startup_macro = *31991       ; enlaza con 1991 al arrancar

[1991](node-main)
rxchannel = USRP/127.0.0.1:34012:32012
duplex = 0
telemdefault = 0
nounkeyct = 1
```

Y en la sección `[nodes]`:

```ini
1990 = radio@127.0.0.1/1990,NONE
1991 = radio@127.0.0.1/1991,NONE
```

`startup_macro` requiere que el grupo de funciones del nodo tenga `3 = ilink,3`. Sin anuncios ni tonos
de cortesía evitas que la telemetría de AllStar se emita en el room. Reinicia y comprueba:

```bash
sudo systemctl restart asterisk
sudo asterisk -rx "rpt lstats 1990"     # debe mostrar 1991 como ESTABLISHED
```

## 7. DVSwitch: segunda instancia hacia el reflector

No modifiques las instancias de `analog_bridge` y `mmdvm_bridge` que ya estén en uso. Crea otras:

```bash
sudo cp /opt/Analog_Bridge/Analog_Bridge.ini /opt/Analog_Bridge/Analog_Bridge_wx.ini
sudo mkdir -p /opt/MMDVM_Bridge_wx
sudo cp /opt/MMDVM_Bridge/{MMDVM_Bridge,MMDVM_Bridge.ini,DVSwitch.ini} /opt/MMDVM_Bridge_wx/
```

### 7.1 `Analog_Bridge_wx.ini`

```ini
[AMBE_AUDIO]
address = 127.0.0.1
txPort = 35113               ; hacia MMDVM_Bridge
rxPort = 35110               ; desde MMDVM_Bridge
ambeMode = YSFN              ; C4FM DN

[USRP]
address = 127.0.0.1
txPort = 32012               ; hacia AllStar
rxPort = 34012               ; desde AllStar
```

Conserva el resto, incluida la configuración del emulador AMBE.

### 7.2 `/opt/MMDVM_Bridge_wx/MMDVM_Bridge.ini`

En `[General]` usa tu indicativo e ID. Deja `Enable=0` en todos los modos y redes excepto:

```ini
[System Fusion]
Enable=1

[System Fusion Network]
Enable=1
LocalAddress=0
LocalPort=3210
GatewayAddress=127.0.0.1     ; IP del reflector
GatewayPort=42002            ; puerto de la instancia en Ameriboard
Debug=0
```

Si hay control remoto u otros puertos de escucha activos, cámbialos o desactívalos para que no choquen
con la instancia original. Usa también otro nombre de archivo de log.

### 7.3 `/opt/MMDVM_Bridge_wx/DVSwitch.ini`

```ini
[YSF]
address = 127.0.0.1
txPort = 35110
rxPort = 35113
txWidePort = 35115
RemotePort = 6083
```

### 7.4 Servicios

`/etc/systemd/system/analog_bridge_wx.service`:

```ini
[Unit]
Description=Analog_Bridge WiRES-X
After=network.target

[Service]
Environment=AnalogBridgeLogDir=/var/log/dvswitch
WorkingDirectory=/opt/Analog_Bridge
ExecStart=/opt/Analog_Bridge/Analog_Bridge /opt/Analog_Bridge/Analog_Bridge_wx.ini
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

`/etc/systemd/system/mmdvm_bridge_wx.service`:

```ini
[Unit]
Description=MMDVM_Bridge WiRES-X
After=network.target analog_bridge_wx.service

[Service]
WorkingDirectory=/opt/MMDVM_Bridge_wx
ExecStart=/opt/MMDVM_Bridge_wx/MMDVM_Bridge /opt/MMDVM_Bridge_wx/MMDVM_Bridge.ini
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now analog_bridge_wx mmdvm_bridge_wx
systemctl status analog_bridge_wx mmdvm_bridge_wx --no-pager
journalctl -u analog_bridge_wx -u mmdvm_bridge_wx -n 50 --no-pager
```

En unos segundos el indicativo del puente debe aparecer en la tarjeta del reflector en Ameriboard.

## 8. Pruebas y ajuste de niveles

Prueba un tramo y un sentido cada vez.

| Paso | Acción | Resultado esperado |
|---|---|---|
| 1 | Arrancar DVSwitch | El puente figura como estación conectada |
| 2 | Hablar desde una Pi-Star en la instancia | El nodo 1990 activa el PTT de la interfaz |
| 3 | Con el HRI-200 conectado, repetir | WIRES-X enciende **LOCAL** y el room te oye |
| 4 | Hablar desde el room | La interfaz detecta COS y la Pi-Star te oye |

Ajuste de niveles:

1. Comprueba que en reposo ni `ON-AIR` ni `LOCAL` queden encendidos.
2. Con `sudo simpleusb-tune-menu`, ajusta el nivel de recepción mientras habla alguien en el room.
3. Ajusta la salida de la interfaz empezando bajo. La entrada del HRI-200 espera unos 100 mVrms; si
   aun al mínimo satura, intercala un divisor resistivo (10 kΩ en serie y 1 kΩ a tierra).
4. Usa la ventana **Audio adjustment** de WIRES-X para vigilar la forma de onda sin recorte.
5. Deja los ajustes finos de `usrpGain` y `tlvGain` de `Analog_Bridge_wx.ini` para el final.

## 9. Problemas frecuentes

| Síntoma | Revisar |
|---|---|
| El room no recibe nada | SQL: pin 6, polaridad (3.3) y que **LOCAL** se encienda |
| **LOCAL** siempre encendido | SQL Active invertido o falta el *pull-up* |
| **LOCAL** se enciende pero sin audio | Pin 5, salida TX de la interfaz, `txmixaset` |
| El reflector no oye al room | Pin 3 → COS, `carrierfrom` |
| COS siempre activo | `carrierfrom` invertido (`usb` / `usbinvert`) |
| Hay COS pero sin audio | Pin 1 → RX, `rxboost`, `rxmixerset` |
| Audio distorsionado | Niveles altos; filtros y pre/de-emphasis deben estar apagados |
| Audio entre 1990 y el reflector no pasa | `rpt lstats 1990`, puertos 32012/34012 y 35110/35113 |
| El puente no aparece en el reflector | `GatewayPort`, instancia activa, que el puente no esté baneado |
| Transmisión que no se suelta | Bucle o polaridad invertida: detén `analog_bridge_wx` y revisa |

Para ver si llega tráfico al reflector:

```bash
sudo ss -lunp | grep 42002
journalctl -u mmdvm_bridge_wx -f
```

## 10. Operación y limitaciones

- **Indicativos:** al pasar por audio analógico, en el reflector aparece siempre el indicativo del
  puente y en WiRES-X tu nodo. No cruzan los indicativos originales, ni GPS, ni mensajes.
- **Calidad:** el audio se decodifica y vuelve a codificar; habrá algo de pérdida y retardo. Conviene
  dejar una pausa entre cambios.
- **Bucles:** debe existir un único camino entre el room y el reflector. No enlaces los nodos 1990/1991
  con tus otros nodos, ni unas la instancia (mismo "grupo de puente") a otra que llegue al mismo room.
- **Tiempo máximo:** configura `totime` en los nodos para cortar una transmisión atascada.
- **Responsabilidad:** eres responsable de identificar la estación y poder apagar el puente. Cumple la
  normativa de tu país y las reglas de cada red y room.
- **Exposición:** los nodos 1990 y 1991 son privados; no los publiques en AllStarLink.

Para apagar el puente sin tocar el resto:

```bash
sudo systemctl stop mmdvm_bridge_wx analog_bridge_wx
```

## 11. Volver atrás

```bash
sudo systemctl disable --now mmdvm_bridge_wx analog_bridge_wx
sudo rm /etc/systemd/system/{mmdvm_bridge_wx,analog_bridge_wx}.service
sudo systemctl daemon-reload
cd /etc/asterisk
for f in rpt.conf simpleusb.conf modules.conf; do sudo cp "$f.antes-wx" "$f"; done
sudo systemctl restart asterisk
```

Los archivos `.antes-wx` reemplazan la configuración actual: si hiciste otros cambios después, quita a
mano solo las secciones de los nodos 1990 y 1991. En WIRES-X restaura los ajustes anotados y vuelve a
conectar el transceptor FM.
