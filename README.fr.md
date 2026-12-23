# SEO & GEO Report

🇬🇧 [English version](README.md)

Des rapports de visibilité **SEO** (Google Search Console, Bing Webmaster Tools), **trafic** (Google Analytics 4), **Google Shopping** (Google Merchant Center, si vous vendez des produits), **visibilité locale** (fiche Google Business Profile), **publicité** (Google Ads) et **GEO** (visibilité dans les assistants IA : ChatGPT, Perplexity, Gemini, AI Overviews…), bilingues FR/EN et très visuels, générés **avec Claude**.

- Vous exportez vos données (ou vous les collez / faites une capture), Claude les comprend, remplit le rapport et rédige l'analyse.
- Le serveur produit un **rapport HTML hébergé** (lien partageable), un **fichier HTML autonome** à télécharger et un **PDF** A4.
- **Deux versions sur la même page : Essentiel et Avancé.** Un sélecteur en haut du rapport bascule entre la version **Essentielle** (couverture, partie 1 et un lexique court : ce qu'un dirigeant doit savoir, sans tableaux denses, un PDF de quelques pages) et la version **Avancée** (le rapport complet avec l'analyse détaillée). Il fonctionne sans JavaScript, y compris dans le fichier HTML téléchargé, au clavier, et l'impression imprime la version affichée. Le rapport s'ouvre par défaut sur la version Essentielle (`options.default_view`, `?view=essential|advanced`, `--view`) et Claude donne les liens des deux : consultation en ligne, PDF essentiel, PDF complet.
- **L'outil ne se connecte jamais à Google** : il ne fait que mettre en forme les données fournies.
- Fonctionne comme **serveur MCP** : connecteur personnalisé claude.ai (connexion OAuth automatique), Claude Desktop, Claude Code, ou en ligne de commande.
- Pour les sites marchands, les données **Google Merchant Center** ajoutent une section « Google Shopping » : clics et impressions des produits (fiches gratuites et annonces Shopping), meilleurs produits, santé du flux produits (produits approuvés, limités, refusés et problèmes à corriger en priorité) et compétitivité prix ; la partie 1 reçoit une carte « Clics Google Shopping ». Sans données Merchant Center, rien ne s'affiche.
- Pour les commerces et établissements locaux, les données **Google Business Profile** (ex Google My Business) ajoutent une section « Fiche Google » : ce qu'est la fiche expliqué simplement, vues par jour, où les clients vous ont trouvé (recherche Google ou Google Maps, mobile ou ordinateur), ce qu'ils ont fait (appels, itinéraires, clics vers le site, messages, réservations), recherches locales qui affichent la fiche, avis (note moyenne en étoiles, répartition des notes, nouveaux avis, taux de réponse, derniers avis tels que rédigés) et complétude de la fiche ; plusieurs établissements sont comparés dans un tableau. La partie 1 reçoit une carte « Actions sur la fiche Google ». Sans données Business Profile, rien ne s'affiche.
- Pour les annonceurs, les données **Google Ads** ajoutent une section « Google Ads (publicité) » : budget dépensé et résultats obtenus (clics, conversions, coût par conversion, retour sur dépense), clics et dépense par jour, répartition par type de campagne et par appareil, affichages perdus faute de budget ou à cause du classement, détail des campagnes, des mots-clés et des recherches, avec les dépenses sans résultat en rouge. La partie 1 reçoit une carte « Résultats de la publicité ». Sans données Google Ads, rien ne s'affiche.
- Le favicon du site est récupéré automatiquement et intégré au rapport ; l'image Docker se met à jour toute seule (Watchtower).

![Aperçu du rapport](docs/screenshot-overview.png)

---

## Démarrage rapide (Docker)

```bash
mkdir seogeo && cd seogeo
curl -fsSLO https://raw.githubusercontent.com/flocom/SEO-GEO-Report/main/docker-compose.yml
docker compose up -d
docker compose logs seogeo      # affiche le mot de passe d'accès généré
```

(ou `git clone https://github.com/flocom/SEO-GEO-Report.git && cd SEO-GEO-Report && docker compose up -d`). L'image est `ghcr.io/flocom/seo-geo-report` (amd64 et arm64). Pour compiler depuis les sources : `docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build`.

C'est tout : **aucune variable n'est obligatoire**. Au premier démarrage, un mot de passe fort est généré, enregistré dans le volume de données (`/data/access-password.txt`) et affiché dans les logs à chaque démarrage :

```
  ACCESS PASSWORD: K79fGXWc1r-KrbXgzbFddyZN
```

Ouvrez <http://localhost:8080> : la page d'accueil affiche l'URL MCP détectée et les instructions de connexion.

Les variables optionnelles sont décrites dans [`.env.example`](.env.example) (copiez-le en `.env` si besoin) : `ACCESS_PASSWORD`, `PUBLIC_URL`, `PORT`, `AUTH_DISABLED`, `MCP_APPS`, `CHROME_PATH`, `UPDATE_CHECK`, `FAVICON_ALLOW_PRIVATE`, `WATCHTOWER_POLL_INTERVAL`, `WATCHTOWER_HTTP_API_TOKEN`, `WATCHTOWER_URL`, `OAUTH_REDIRECT_ALLOWLIST`.

### Mises à jour automatiques

Le `docker-compose.yml` inclut [Watchtower](https://github.com/nicholas-fedor/watchtower) (fork maintenu) : toutes les heures (`WATCHTOWER_POLL_INTERVAL`, en secondes), il vérifie si une nouvelle image `ghcr.io/flocom/seo-geo-report:latest` a été publiée et redémarre **uniquement** le conteneur seogeo (label `com.centurylinklabs.watchtower.enable=true`). Les données du volume sont conservées. Le serveur vérifie aussi les nouvelles versions sur GitHub toutes les 6 h et l'indique sur la page d'accueil et dans les logs (`UPDATE_CHECK=false` pour désactiver). Mise à jour manuelle : `docker compose pull && docker compose up -d`.

### Page /admin : vérifier et mettre à jour en un clic

Ouvrez `https://<votre-serveur>/admin` (lien aussi sur la page d'accueil) et connectez-vous avec le **mot de passe d'accès**. La page, en français ou en anglais, affiche :

- la version installée, le build et la durée de fonctionnement ;
- la dernière version publiée sur GitHub (tag, date, notes de version, lien) et l'état : **À jour** / **Mise à jour disponible**, avec l'heure de la dernière vérification ;
- si les mises à jour automatiques (Watchtower) sont configurées et joignables.

Boutons :

- **Rechercher les mises à jour** interroge GitHub immédiatement (au plus une fois par minute).
- **Mettre à jour maintenant** demande à Watchtower de télécharger la nouvelle image et de redémarrer le service (1 à 3 minutes ; rapports et mot de passe conservés). La page suit le redémarrage toute seule et affiche « Mis à jour vers vX ». Si aucune nouvelle version n'est annoncée, le bouton devient **Forcer la mise à jour** (nouveau téléchargement du même tag).

Fonctionnement : le conteneur seogeo n'a jamais accès au socket Docker. Il appelle l'API HTTP de Watchtower (`POST /v1/update`), activée dans le `docker-compose.yml` fourni en conservant les vérifications horaires, joignable **uniquement sur le réseau interne de compose** (port non publié) et protégée par un jeton aléatoire généré au premier démarrage par le service ponctuel `watchtower-token` et partagé via le volume `watchtower-api`. Rien à configurer. En option : `WATCHTOWER_HTTP_API_TOKEN` (votre propre jeton, ou un chemin de fichier, pour les deux services) et `WATCHTOWER_URL` (par défaut `http://watchtower:8080`), voir [`.env.example`](.env.example).

Quand la mise à jour en un clic n'est pas disponible, la page indique quoi faire :

- **ancien fichier compose** (sans API Watchtower) : reprenez le nouveau `docker-compose.yml`, ou collez l'extrait affiché sur la page ;
- **compilé depuis les sources** (`docker-compose.build.yml`) : `git pull`, puis `docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build` ;
- **exécutable hors Docker** : téléchargez la nouvelle version.

Automatisation : `GET /admin/api/status` (JSON) et `POST /admin/api/update` avec `Authorization: Bearer <mot de passe d'accès>`.

### Détection automatique de l'URL

Pas de `BASE_URL` à configurer : pour chaque requête, le serveur reconstruit son URL publique à partir des en-têtes `Forwarded` (RFC 7239), `X-Forwarded-Proto` / `X-Forwarded-Host` / `X-Forwarded-Port`, `CF-Visitor` (Cloudflare) puis `Host`. Les métadonnées OAuth, l'en-tête `WWW-Authenticate` et les liens des rapports utilisent donc automatiquement la bonne adresse, derrière n'importe quel reverse proxy. `PUBLIC_URL` permet de forcer une valeur si votre proxy ne transmet pas ces en-têtes.

## Exposer le serveur en HTTPS (requis pour claude.ai)

claude.ai doit pouvoir joindre le serveur via une URL publique en **HTTPS**.

**Cloudflare Tunnel (le plus simple, sans ouvrir de port)** — décommentez le service `cloudflared` dans `docker-compose.yml` :

- *Tunnel nommé* (URL stable, compte Cloudflare gratuit) : Zero Trust → Networks → Tunnels → créer un tunnel, mettez le jeton dans `.env` (`TUNNEL_TOKEN=...`) et ajoutez un « Public Hostname » (ex. `seo.mondomaine.fr`) vers `http://seogeo:8080`.
- *Tunnel rapide* (sans compte, pour tester) : URL `https://xxx.trycloudflare.com` visible dans `docker compose logs cloudflared` (elle change à chaque redémarrage).

**Caddy** (certificat automatique) :

```
seo.mondomaine.fr {
    reverse_proxy localhost:8080
}
```

**Traefik** (labels sur le service `seogeo`) :

```yaml
labels:
  - traefik.enable=true
  - traefik.http.routers.seogeo.rule=Host(`seo.mondomaine.fr`)
  - traefik.http.routers.seogeo.entrypoints=websecure
  - traefik.http.routers.seogeo.tls.certresolver=letsencrypt
  - traefik.http.services.seogeo.loadbalancer.server.port=8080
```

**nginx** : `proxy_pass http://127.0.0.1:8080;` avec `proxy_set_header Host $host;` et `proxy_set_header X-Forwarded-Proto $scheme;`.

## Connecter claude.ai

1. claude.ai → **Paramètres → Connecteurs → Ajouter un connecteur personnalisé** (Settings → Connectors → Add custom connector).
2. Nom : `SEO GEO Report`, URL : `https://seo.mondomaine.fr/mcp`. Laissez vides les champs OAuth avancés (enregistrement dynamique automatique).
3. Cliquez sur **Connecter** : une page de connexion du serveur s'ouvre, saisissez le mot de passe d'accès → **Autoriser**.
4. Dans une conversation, activez le connecteur (menu « Recherche et outils ») et demandez par exemple : *« Fais-moi le rapport SEO & GEO de monsite.fr pour le dernier trimestre »*. Le prompt **create_seo_geo_report** est aussi disponible.

La connexion survit aux redémarrages du conteneur (clients et jetons sont conservés, hachés, dans `/data/oauth.json`) ; les jetons d'accès durent 1 h et sont renouvelés automatiquement (rotation des refresh tokens, 90 jours).

Le connecteur est ensuite aussi disponible dans **Claude Desktop** et l'application mobile (même compte).

## Claude Code

```bash
claude mcp add --transport http seogeo https://seo.mondomaine.fr/mcp \
  --header "Authorization: Bearer VOTRE_MOT_DE_PASSE"
```

Le mot de passe d'accès est accepté directement comme jeton Bearer. Sans `--header`, lancez `/mcp` dans Claude Code pour vous connecter via OAuth. En local : `http://localhost:8080/mcp`.

## Claude Desktop (configuration manuelle)

Recommandé : ajoutez le connecteur comme sur claude.ai. Alternatives dans `claude_desktop_config.json` :

```json
{
  "mcpServers": {
    "seogeo": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://seo.mondomaine.fr/mcp",
               "--header", "Authorization: Bearer VOTRE_MOT_DE_PASSE"]
    }
  }
}
```

ou entièrement en local (stdio, via Docker ou le binaire) :

```json
{
  "mcpServers": {
    "seogeo": {
      "command": "docker",
      "args": ["run", "-i", "--rm", "-v", "seogeo_seogeo-data:/data", "ghcr.io/flocom/seo-geo-report:latest", "mcp"]
    }
  }
}
```

(`seogeo_seogeo-data` = nom du volume créé par Compose, vérifiable avec `docker volume ls`.) En mode stdio, les rapports sont écrits dans le dossier de données et l'outil renvoie le chemin des fichiers (ou les URLs si `PUBLIC_URL` est défini).

## Déroulé typique avec Claude

> **Vous** : Fais-moi le rapport SEO & GEO de maison-lumen.fr pour juillet–septembre, comparé au trimestre précédent, en français.
>
> **Claude** : *(lit le guide)* Pour cela j'ai besoin de : 1) l'export Search Console (Performances → Résultats de recherche → dates « Comparer » → Exporter) ; 2) l'export GA4 (Acquisition de trafic par groupe de canaux et par source/support, pages de destination) ; 3) si vous vendez des produits, vos exports Google Merchant Center (performances par produit et par jour, produits avec leur état, problèmes, compétitivité prix) ; 4) si vous avez une boutique ou un local, les chiffres de votre fiche Google Business Profile (page Performances : vues, appels, itinéraires, clics vers le site, recherches ; avis) ; 5) si vous faites de la publicité sur Google, vos exports Google Ads (campagnes, termes de recherche, mots-clés, appareils) ; 6) si vous en avez, quelques tests dans ChatGPT / Perplexity / Gemini : votre site est-il cité ?
>
> **Vous** : *(joint le zip Search Console, deux CSV GA4 et colle un tableau de tests)*
>
> **Claude** : *(create_report → import_search_console_csv × 6 → import_analytics_csv × 2 → set_geo → set_narrative → validate_report → render_report)* Voici votre rapport, en deux versions : Essentielle (les résultats clés, pour vous) et Avancée (l'analyse complète, pour votre équipe), chacune en ligne et en PDF, plus le fichier HTML. Points clés : clics Google +36 %, trafic depuis les IA ×2,6 (ChatGPT en tête), CTR en baisse sur les pages les plus vues…

Outils MCP exposés : `get_report_guide`, `create_report`, `update_meta`, `set_search_console`, `set_bing`, `set_analytics`, `set_merchant_center`, `set_business_profile`, `set_google_ads`, `set_geo`, `set_narrative`, `add_text_section`, `update_text_section`, `remove_text_section`, `set_options`, `import_search_console_csv`, `import_bing_csv`, `import_merchant_center_csv`, `import_business_profile_csv`, `import_google_ads_csv`, `import_analytics_csv`, `validate_report`, `render_report`, `generate_report`, `get_report`, `list_reports`, `duplicate_report`, `delete_report` ; prompt `create_seo_geo_report` ; ressources `seogeo://guide`, `seogeo://schema`, `seogeo://example/fr`, `seogeo://example/en`.

**MCP Apps** : sur les hôtes compatibles, `render_report` / `generate_report` affichent le rapport directement dans la conversation (ressource `ui://seogeo/report-viewer.html`). Désactivable avec `MCP_APPS=false` ; les autres hôtes reçoivent simplement les liens.

## Exports : HTML et PDF

| Lien | Contenu |
|---|---|
| `/r/<jeton>` | rapport en ligne (`?lang=en` pour l'autre langue ; `?view=essential` ou `?view=advanced` choisit la version affichée à l'ouverture ; les deux se combinent) |
| `/r/<jeton>/download` | fichier HTML autonome avec les deux versions (CSS et graphiques SVG intégrés, aucune dépendance) |
| `/r/<jeton>.pdf` (ou `/r/<jeton>/pdf`) | PDF A4 : `?view=essential` (couverture et résultats clés, quelques pages) ou `?view=advanced` (rapport complet) ; par défaut la version par défaut du rapport ; `?download=1` pour forcer le téléchargement |

La page contient les deux versions du rapport. `render_report` et `generate_report` renvoient `view_essential_url`, `view_advanced_url`, `pdf_essential_url`, `pdf_advanced_url` et `html_download_url` ; `html_url` et `pdf_url` fonctionnent toujours et ouvrent la version par défaut (`options.default_view` : `essential` par défaut, ou `advanced` ; les outils acceptent aussi un paramètre `view`).

Le PDF est produit par Chromium sans interface (inclus dans l'image Docker avec les polices Noto / DejaVu / emoji ; le texte du rapport utilise la police Inter intégrée à la page, identique partout), mis en cache dans le dossier de données (un fichier par langue et par version) et régénéré quand le rapport change. Hors Docker, Chromium ou Google Chrome est détecté automatiquement (`CHROME_PATH` pour forcer) ; s'il est absent, l'export HTML fonctionne toujours et l'erreur PDF est expliquée. `render_report` accepte `format` = `html` (défaut), `pdf` ou `both`, et `include_html` / `include_pdf` pour joindre le document à la réponse.

## Ligne de commande

```bash
seogeo example --lang fr > data.json        # rapport de démonstration complet
seogeo schema > schema.json                 # schéma JSON du format
seogeo validate -i data.json                # erreurs, avertissements, complétude
seogeo render -i data.json -o rapport.html  # HTML autonome
seogeo render -i data.json -o rapport.pdf   # PDF (Chromium requis)
seogeo render -i data.json -o essentiel.pdf --view essential   # PDF court (version Essentielle)
seogeo render -i - --lang en < data.json > report.html
seogeo import-gsc export-gsc.zip -o gsc.json            # zip ou dossier de CSV Search Console
seogeo import-gsc export-gsc.zip --into data.json -o data.json
seogeo import-bing exports-bing/ --into data.json -o data.json   # zip, dossier ou un seul CSV Bing Webmaster Tools
seogeo import-ga4 canaux.csv sources.csv --into data.json -o data.json
seogeo import-gmc produits.csv jours.csv statuts.csv problemes.csv --into data.json -o data.json   # exports Merchant Center
seogeo import-gbp performances.csv mots-cles.csv avis.csv --into data.json -o data.json      # exports Business Profile
seogeo import-gads campagnes.csv termes.csv jours.csv --into data.json -o data.json          # exports Google Ads
seogeo serve            # serveur HTTP (MCP /mcp, OAuth, hébergement des rapports)
seogeo mcp              # serveur MCP stdio
seogeo version
```

Des binaires (Linux, macOS, Windows ; amd64/arm64) sont joints à chaque [release](https://github.com/flocom/SEO-GEO-Report/releases). Compilation : `go build -o seogeo ./cmd/seogeo` (Go 1.26). Avec Docker : `docker compose run --rm seogeo render -i /data/data.json -o /data/rapport.pdf`. `render --no-favicon` désactive la récupération du favicon.

## Format des données

Un rapport est un document JSON (`seogeo schema` pour le schéma complet, `examples/demo-fr.json` et `examples/demo-en.json` pour des exemples) :

- `meta` : site, période, période de comparaison, langue (`fr`/`en`), auteur, client, logo, couleur, favicon (`favicon_url` : vide = récupéré automatiquement depuis `site_url`, `none` = aucun) ;
- `search_console` : totaux (clics, impressions, CTR, position), séries quotidiennes, requêtes, pages, pays, appareils, apparence, marque/hors marque, indexation, Core Web Vitals ;
- `bing` : données Bing Webmaster Tools : totaux, séries quotidiennes, mots-clés et pages (même structure que `search_console`), `ai_performance` (citations dans Copilot, pages citées, requêtes d'ancrage, citations par jour) ;
- `analytics` : totaux (tous canaux et recherche organique), séries quotidiennes, canaux, sources/supports (les assistants IA y sont détectés automatiquement), pages de destination ;
- `merchant_center` (facultatif) : données Google Merchant Center : totaux (clics, impressions, CTR, conversions, valeur), séries quotidiennes, programmes (fiches gratuites, annonces Shopping…), produits, catégories, marques, pays, `product_status` (approuvés / limités / refusés / en attente), `issues` (problèmes du flux), `price_benchmarks` (prix vs prix de référence) ;
- `business_profile` (facultatif) : fiche Google Business Profile : totaux (vues réparties entre recherche Google / Google Maps et mobile / ordinateur, interactions, appels, clics vers le site, demandes d'itinéraire, messages, réservations, commandes), `locations` (un établissement par ligne), séries quotidiennes, `search_keywords` (avec `below_threshold` pour « <15 »), `reviews` (note moyenne, nombre d'avis, nouveaux avis, taux de réponse, répartition des notes, derniers avis), publications, photos, `profile_completeness`, `checklist` ;
- `google_ads` (facultatif) : totaux (clics, impressions, coût, conversions, valeur de conversion, taux d'impressions et parts perdues ; CTR, coût par clic, taux de conversion, coût par conversion et ROAS sont calculés), séries quotidiennes, `campaigns`, `ad_groups`, `keywords` (type de correspondance, niveau de qualité), `search_terms`, `devices` ; montants dans la devise `meta.currency` ;
- `geo` : trafic venant des IA, tests de citations, part de voix, AI Overviews, robots IA ;
- `narrative` : synthèse, points forts, points d'attention, actions, recommandations, commentaires par section ;
- `sections` : sections Markdown libres ; `options` : affichage.

Exports Google Merchant Center à fournir (facultatif, avec une période de comparaison) : performances par produit, par jour et par méthode marketing (fiches gratuites / annonces Shopping), éventuellement par catégorie ou pays ; Produits → Tous les produits (téléchargement avec l'état de chaque produit) ; Produits → À traiter (problèmes et nombre de produits concernés) ; Compétitivité prix (votre prix comparé au prix de référence). Les CSV s'importent tels quels, en français ou en anglais.

Fiche Google Business Profile à fournir (facultatif, pour les établissements locaux) : la page **Performances** de la fiche sur la période (vues par recherche Google / Google Maps et mobile / ordinateur, appels, demandes d'itinéraire, clics vers le site, messages, réservations, recherches utilisées pour trouver l'établissement), les avis (note moyenne, nombre d'avis, nouveaux avis, taux de réponse, quelques avis récents) et la liste des informations renseignées. Avec plusieurs établissements, l'export groupé « Statistiques » donne une ligne par code de magasin. Les CSV (performances, métriques quotidiennes, mots-clés, avis) s'importent tels quels, en français ou en anglais. Claude range ces chiffres dans la section dédiée, jamais dans une section de texte libre.

Exports Google Ads à fournir (facultatif, pour les annonceurs, avec une période de comparaison) : les tableaux **Campagnes**, **Termes de recherche**, **Mots clés**, **Groupes d'annonces** et **Appareils**, et les campagnes segmentées par jour pour les courbes. Ajoutez si possible les colonnes de taux d'impressions sur le Réseau de Recherche. Les CSV s'importent tels quels, en français ou en anglais.

Conventions : **pourcentages en pourcent** (3,2 % → `3.2`), dates `AAAA-MM-JJ`, durées en secondes, chaque indicateur sous la forme `{"current": …, "previous": …}` (la valeur précédente alimente les visuels de progression).

## Sécurité

- `/mcp` exige un jeton Bearer : jeton OAuth émis par le serveur (OAuth 2.1, PKCE S256 obligatoire, enregistrement dynamique limité aux callbacks claude.ai / claude.com / localhost, codes à usage unique valables 5 min, jetons opaques stockés hachés en SHA-256) **ou** le mot de passe d'accès. Les mauvais mots de passe sont limités (8 essais / 15 min par IP).
- Utilisez un mot de passe long si vous définissez `ACCESS_PASSWORD` (le mot de passe généré fait 24 caractères aléatoires). Pour le changer, modifiez/supprimez `access-password.txt` dans le volume ou définissez `ACCESS_PASSWORD`, puis redémarrez. Supprimer `/data/oauth.json` révoque tous les clients.
- **Les rapports publiés (`/r/<jeton>`) ne demandent pas d'authentification** : l'URL contient un jeton aléatoire de 192 bits impossible à deviner. Toute personne disposant du lien peut lire le rapport : partagez-le comme un lien « accessible à toute personne disposant du lien ». Supprimer le rapport (`delete_report`) désactive le lien. Les pages sont marquées `noindex`.
- `AUTH_DISABLED=true` ouvre le serveur à quiconque peut le joindre : à réserver à un usage local.
- Les en-têtes `X-Forwarded-*` sont pris en compte sans liste de proxys de confiance (pour la détection automatique) ; ils n'influencent que les URLs renvoyées à celui qui les envoie.
- Le conteneur tourne en utilisateur non-root ; les données sont dans le volume `seogeo-data` (`/data`).
- La récupération du favicon refuse les adresses privées, locales et de métadonnées cloud (protection SSRF, `FAVICON_ALLOW_PRIVATE=true` pour un intranet), limite la taille des fichiers et rejette les SVG contenant du script ou des références externes.
- Watchtower a accès au socket Docker : retirez le service `watchtower` si vous préférez mettre à jour manuellement. Son API HTTP (utilisée par `/admin`) n'est jamais publiée hors du réseau compose et exige un jeton aléatoire, qui n'est jamais envoyé au navigateur.
- `/admin` est protégé par le mot de passe d'accès (même limitation des tentatives que la connexion OAuth), avec un cookie de session `HttpOnly`, `SameSite=Strict` (8 h, `Secure` en HTTPS), des jetons CSRF et un contrôle d'origine sur chaque action, et des pages `no-store`.

## Licence

[MIT](LICENSE) © 2026 flocom

Les rapports intègrent un sous-ensemble de la police [Inter](https://rsms.me/inter/) (© The Inter Project Authors), sous licence SIL Open Font License 1.1 : voir [internal/render/assets/fonts/LICENSE-Inter.txt](internal/render/assets/fonts/LICENSE-Inter.txt).
