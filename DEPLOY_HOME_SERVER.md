# Mettre Bombz sur un serveur à la maison

Le jeu tourne dans un conteneur Docker qui n'écoute que sur la machine (`127.0.0.1:5555`). Nginx s'occupe du nom de domaine et du HTTPS. L'exemple utilise `bombz.gab1.fr`.

## Première installation

Il faut Docker avec Compose, Nginx, Certbot, un nom de domaine qui pointe vers le serveur, et les ports 80 et 443 ouverts.

1. Récupérer le code et lancer le jeu :

   ```bash
   git clone https://github.com/GabinFqt/bombz.git ~/bombz
   cd ~/bombz
   docker-compose up -d --build
   curl -I http://localhost:5555   # doit répondre 200
   ```

2. Obtenir le certificat :

   ```bash
   sudo mkdir -p /var/www/certbot
   sudo certbot certonly --nginx -d bombz.gab1.fr
   ```

3. Installer la configuration de Nginx (changer le nom de domaine dedans si besoin) :

   ```bash
   sudo cp nginx.conf /etc/nginx/sites-available/bombz.gab1.fr
   sudo ln -s /etc/nginx/sites-available/bombz.gab1.fr /etc/nginx/sites-enabled/
   sudo nginx -t && sudo systemctl reload nginx
   ```

Le conteneur redémarre tout seul avec la machine.

## Mettre à jour

```bash
cd ~/bombz
git pull
docker-compose build
docker-compose down
docker-compose up -d
```

Les parties sont en mémoire : un redémarrage coupe celles en cours.

## En cas de problème

| Symptôme | À regarder |
| --- | --- |
| Erreur 502 | `docker ps`, puis `docker logs bombs-server` |
| La page s'affiche mais « Connexion perdue » | Nginx doit transmettre `Host`, `Upgrade` et `Connection` : le serveur refuse les connexions venues d'un autre domaine |
| Certificat expiré | `sudo certbot renew --dry-run` |
| Autre | `/var/log/nginx/bombz.gab1.fr.error.log` |
