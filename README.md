# cawo

**cawo** es un proyecto de hobby, y es una alternativa a Docker. **cawo** está más optimizado, lo malo es que es una tool nueva, así que no va a funcionar muy bien.

## ¿Cómo instalar?

Para instalar, tienes que compilar el código.

* Paso 1: Instalar Go desde su página web.
* Paso 2: Descargar el código.
* Paso 3: Usar este comando: 
```bash
yourusr@os$ go build -o cawo main.go && sudo mv cawo /usr/local/bin/ # o si no, instala make, y usa el comando "make compile"
```

Y, ¡listo! usa el comando ***cawo*** para probar si funciona, o no.

## Licencia

La licencia de este proyecto es **APACHE-2.0**, puedes leerte un poco la licencia si quieres contribuir :)