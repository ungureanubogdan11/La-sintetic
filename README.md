# La Sintetic

Aplicație web propusă pentru organizarea meciurilor de fotbal pe teren sintetic. Organizatorul publică un meci pe un teren pe care l-a rezervat deja. Jucătorii văd unde și când se joacă, ce posturi sunt libere și cât îi revine fiecăruia din costul terenului.

## Funcționalități 

- **Organizarea meciurilor.** Un membru va putea crea, modifica și șterge propriile anunțuri. Pentru fiecare meci va preciza terenul, orașul, data, ora de început și de sfârșit, formatul de joc și tariful total.
- **Căutare și filtrare.** Pagina principală va afișa următoarele meciuri cu locuri libere. Catalogul va permite căutare după teren, filtrare după oraș, dată și post disponibil, sortare după ora de început sau cost estimat și afișare paginată.
- **Înscrieri pe posturi.** Jucătorul va alege portar sau jucător de câmp. La 5 contra 5 vor fi disponibile două locuri de portar și opt de câmp. Un jucător va putea avea o singură înscriere activă la același meci.
- **Listă de așteptare.** După ocuparea unui post, înscrierile pentru acel post vor intra în așteptare, în ordine cronologică. La retragerea unui participant înainte de ora de început, primul jucător în așteptare pe postul eliberat va fi confirmat automat.
- **Cost pe jucător.** Estimarea va fi tariful total împărțit la numărul de jucători confirmați și se va actualiza după fiecare schimbare. Până la prima confirmare se va afișa doar tariful total.
- **Profiluri publice sau private.** Membrii își vor putea edita numele, e-mailul, fotografia și vizibilitatea profilului. Un profil public va fi vizibil oricui. Un profil privat va fi vizibil doar proprietarului, administratorului și colegilor confirmați la un meci comun, iar ceilalți vor vedea „Anonim” în locul numelui. E-mailul va fi folosit pentru autentificare și nu va apărea pe profil.

## Roluri

| Rol | Drepturi |
| --- | --- |
| Vizitator | Consultă anunțurile publice și poate crea un cont. |
| Membru | Își gestionează profilul, propriile meciuri și propriile înscrieri. |
| Administrator | Are drepturi complete asupra resurselor și gestionează conturile și rolurile. |

Organizatorul este membrul care a creat meciul. Drepturile sale de organizare se aplică acelui meci.

## Implementare 

- **Go și Gin** pentru API. Handlerele vor procesa cererile HTTP, serviciile vor aplica regulile de înscriere, iar repository-urile vor gestiona accesul la date.
- **PostgreSQL și GORM** pentru persistență, cu migrații versionate prin golang-migrate.
- **JWT și bcrypt** pentru autentificare și stocarea parolelor. Middleware-ul va verifica tokenul și rolul, iar serviciile vor verifica proprietarul resursei.
- **Validare în interfață și pe server** pentru câmpuri obligatorii, tarif și interval orar. Serverul va verifica disponibilitatea în momentul confirmării pentru a preveni ocuparea simultană a ultimului loc.
- **Răspunsuri JSON standardizate** și coduri HTTP pentru succes, date invalide, autentificare necesară, acces interzis, resurse inexistente și erori interne.
- **SeaweedFS**, compatibil S3, pentru stocarea fotografiilor de profil.
- **Date demonstrative** cu meciuri în mai multe orașe și înscrieri confirmate sau în așteptare.

## Exemplu pentru demonstrație

La un meci de 5 contra 5, ambele locuri de portar sunt ocupate și mai există un loc de câmp. Un al treilea portar intră în așteptare, în timp ce un jucător de câmp se poate înscrie imediat. Dacă unul dintre portarii confirmați se retrage, aplicația promovează automat portarul din așteptare. Pentru un teren de 300 de lei și zece participanți confirmați, contribuția estimată este de 30 de lei de persoană.

## Rulare locală

Necesită Docker Engine cu pluginul Compose v2 (≥ 2.22, pentru `--watch`). Pe Windows se poate folosi Docker Engine instalat în WSL2.

```bash
cp .env.example .env
docker compose up --build --watch   # --watch: rebuild API la modificări în src/, sync + HMR pentru src-client/
```

### Date demonstrative

Scriptul `src/seeds/seed.sql` adaugă un administrator, 40 de jucători și 22 de meciuri (viitoare, trecute și anulate) în Iași, București și Cluj-Napoca, cu înscrieri confirmate și în așteptare.

```bash
docker compose run --rm seed
```

- Administrator: `admin@demo.test`. Jucător: de exemplu `mihai.ionescu@demo.test`. Parola tuturor conturilor demonstrative: `parola123`.
- Conturile și meciurile existente rămân neschimbate, iar o a doua rulare nu mai adaugă nimic.
- Datele meciurilor se calculează față de ziua încărcării. Pentru un set nou: `docker compose down -v` (**șterge toată baza de date**), apoi `docker compose up -d --build` și din nou comanda de mai sus.
- Doar pentru dezvoltare și demonstrații: parola este publică, deci scriptul nu se rulează pe o bază de date accesibilă public.

### Structura backend (`src/`)

```
src/
├─ cmd/api/            punctul de intrare: config → DB → repositories → services → handlers
├─ internal/
│  ├─ config/          variabile de mediu
│  ├─ database/        conexiunea GORM la PostgreSQL
│  ├─ handlers/        controllere HTTP (Gin)
│  ├─ services/        logica de business
│  ├─ repositories/    acces la date
│  ├─ models/          entități GORM
│  ├─ middleware/      recovery, autentificare JWT, RBAC
│  ├─ picture/         prelucrarea fotografiilor de profil
│  ├─ storage/         stocarea fișierelor (S3)
│  ├─ apperror/        erori de domeniu (independente de HTTP)
│  └─ httpx/           răspunsuri JSON standardizate
├─ migrations/         scripturi golang-migrate
└─ seeds/              date demonstrative
```
