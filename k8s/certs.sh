set -euo pipefail

SERVICES=(inmuebles back servicios)
NS=default
DAYS=365 # Vigencia de 1 año

mkdir -p certs
cd certs

# CA propia
openssl genrsa -out ca.key 4096 # Generar llave privada
openssl req -x509 -new -nodes -key ca.key -sha256 -days $DAYS \
  -subj "/CN=SmartHouse CA" -out ca.crt # Crear certificado firmado por sí mismo

# Un certificado por servicio
for svc in "${SERVICES[@]}"; do
  openssl genrsa -out $svc.key 2048
  openssl req -new -key $svc.key -subj "/CN=$svc" -out $svc.csr

  cat > $svc.ext <<EXT # Archivo de extensiones (reglas del certificado)
subjectAltName = DNS:$svc, DNS:$svc.$NS, DNS:$svc.$NS.svc, DNS:$svc.$NS.svc.cluster.local, DNS:localhost
extendedKeyUsage = serverAuth, clientAuth
keyUsage = digitalSignature, keyEncipherment
EXT

# CA firma
  openssl x509 -req -in $svc.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
    -out $svc.crt -days $DAYS -sha256 -extfile $svc.ext
  rm -f $svc.csr $svc.ext
done

echo "Certificados generados en $(pwd):"
ls -1 *.crt *.key