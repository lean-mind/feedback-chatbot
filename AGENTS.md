# Instrucciones para agentes

Chatbot de feedback para cursos: servidor Go (`server/`, solo librería estándar, arquitectura hexagonal) y widget Vue 3 como Web Component (`widget/`).

- Arrancar todo: `npm run setup` (una vez; es interactivo: pregunta por modelo falso o real) y `npm run dev`. Sin `LLM_API_KEY` usa un modelo falso. Si no hay terminal, `setup` no pregunta y deja el falso.
- Ver el dashboard sin alumnos reales: `npm run seed` (datos inventados en `server/.data`, se niega si ya hay datos) y `npm run dashboard` (en una terminal pregunta dónde publicar: `dashboard.html` o una página «Feedback» en cada curso de Notion; exige una API key real, del `.env` o del terminal; nunca usa el modelo falso).
- Exportar datos: `npm run export` pregunta a dónde (CSV, copia JSON Lines o Notion) y qué; con flags o sin terminal no pregunta.
- Comprobar: `npm run check`. No uses `make` ni scripts bash: el proyecto debe funcionar en Windows.
- Reglas por área, en `.agents/skills/`: `go-hexagonal-server`, `brand-ui-system`, `widget-public-contract`, `integrate-feedback-widget`. Léelas antes de tocar esa parte.
- Nunca escribas claves de API ni datos de alumnos en ficheros, logs o commits. `.env` está ignorado por Git.
- Commits convencionales, sin atribuciones de IA.
