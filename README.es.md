<p align="center">
  <img src="assets/Icon.png" alt="Icono de GoPad" width="144" height="144" />
</p>

<h1 align="center">GoPad</h1>

<p align="center">Configura tu mando. Sin cuentas, sin perfiles, solo juega.</p>

[English](README.md) · **Español**

GoPad es una aplicación para Linux que permite configurar mandos Bluetooth
compatibles. Lee la configuración actual del mando, te deja editarla y escribe
solo la sección que cambias.

## Instalación

GoPad está disponible actualmente para Linux (x64 y ARM64). Descarga el
paquete que corresponda a tu distribución y arquitectura desde la página de
versiones:

- **AppImage** (portable, para cualquier distribución Linux):

  ```sh
  chmod +x gopad-0.1.0-linux-<arch>.AppImage
  ./gopad-0.1.0-linux-<arch>.AppImage
  ```

- **Debian/Ubuntu** (`.deb`):

  ```sh
  sudo apt install ./gopad-0.1.0-linux-<arch>.deb
  ```

- **Arch Linux** (`.pkg.tar.gz`):

  ```sh
  sudo pacman -U ./gopad-0.1.0-linux-<arch>.pkg.tar.gz
  ```

Sustituye `<arch>` por `x64` para Intel/AMD o `arm64` para ARM.

Después de instalar el paquete `.deb` o el de Arch, inicia **GoPad** desde el
menú de aplicaciones o ejecuta `gopad` en una terminal.

## Uso de GoPad

### 1. Conecta tu mando

1. Enciende tu mando y ponlo en modo de emparejamiento.
2. Abre la sección **Conexión**.
3. Espera a que GoPad busque mandos cercanos.
4. Selecciona **Conectar** junto a tu mando.

Los mandos compatibles aparecen con la etiqueta **Compatible**. Los
dispositivos no compatibles se marcan como **No compatible**.

Cuando el mando esté conectado, GoPad lo mostrará en la sección **Conexión** y
activará las opciones de configuración que admita ese mando.

### 2. Comprueba la vista previa

La sección **Mando** muestra una vista previa en vivo de tu mando. Pulsa
botones, mueve los sticks y acciona los gatillos para comprobar que GoPad
recibe la entrada. Los datos de movimiento compatibles se muestran debajo de la
vista previa.

### 3. Configura tu mando

Las opciones disponibles dependen de lo que admita tu mando. Las opciones no
compatibles se ocultan automáticamente.

**Mapeo de botones**

- **Sticks** — ajusta el comportamiento y la curva de respuesta de los sticks.
- **Gatillos** — ajusta el comportamiento y la curva de respuesta de los
  gatillos.
- **Mapeo de botones** — reasigna botones físicos a otras salidas.

Al editar una curva, elige un ajuste (**Predeterminada**, **Rápida**, **Lenta**,
**Suave**, **Fina** o **Personalizada**) o arrastra los dos puntos de control.
Al arrastrar un punto, la curva pasa a **Personalizada**.

Para reasignar un botón, selecciona su fila y pulsa el botón que quieras
asignar.

**Funciones especiales**

- **Luces** — cambia el color y las zonas de los LED.
- **Vibración** — ajusta la intensidad de la vibración.
- **Modo turbo** — alterna cada botón compatible entre **Desactivado**,
  **Manual** y **Automático**.
- **Macros** — graba secuencias de botones y sticks. Cada paso tiene un
  mantener y una pausa mínimos de 20 ms, con incrementos de 5 ms. Las macros
  pueden repetirse y puedes limpiar una ranura para restaurar su valor
  predeterminado.

Cada pantalla de configuración tiene los botones **Restablecer** y **Guardar**
en el pie. Los cambios se mantienen como borrador hasta que pulsas **Guardar**,
y solo se escribe en el mando la sección actual. **Restablecer** devuelve esa
sección a los valores leídos del mando.

### 4. Consulta la información del mando

Abre **Información** para ver el nombre, las características, el estado del
firmware y las funciones compatibles del mando. Pulsa **Editar** para
establecer una marca y un modelo personalizados, y usa **Ver manual** para
buscar el manual del mando en internet.

### 5. Ajustes

Usa **Ajustes** para cambiar entre inglés y español, y entre tema claro y
oscuro.

## Desconectar

Abre **Conexión** y selecciona **Desconectar** para liberar el mando.
