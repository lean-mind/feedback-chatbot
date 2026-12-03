// Spanish copy of the widget. It ships inside the bundle, independent from the host page.
export const copy = {
  botName: 'Sirvi',
  botRole: 'Mascota de Sirviendo Código',
  launcherLabel: 'Abrir el chat de feedback con Sirvi',
  closeLabel: 'Cerrar el chat de feedback',
  dismissTeaserLabel: 'Descartar la invitación',
  panelLabel: 'Chat de feedback del curso',
  inputLabel: 'Tu mensaje para Sirvi',
  inputPlaceholder: 'Escribe tu respuesta…',
  send: 'Enviar',
  typing: 'Sirvi está escribiendo…',
  conversationLabel: 'Conversación con Sirvi',
  you: 'Tú',
  errors: {
    network: 'No he podido conectar con Sirvi. Revisa tu conexión e inténtalo de nuevo.',
    timeout: 'Sirvi tarda demasiado en responder. Inténtalo de nuevo en un momento.',
    busy: 'Has enviado muchos mensajes seguidos. Espera un minuto y vuelve a intentarlo.',
    server: 'Sirvi se ha liado al responder. Inténtalo de nuevo en un momento.',
  },
  feedbackSaved: 'Feedback registrado. ¡Gracias!',
  conversationComplete: 'Conversación terminada. Puedes cerrar el chat.',
  teasers: {
    'course-start': '¡Te damos la bienvenida! ¿Me cuentas qué esperas de este curso?',
    'module-completed': '¡Has terminado «{module}»! ¿Qué tal te ha ido?',
    'open-conversation': '¿Quieres contarme algo sobre el curso?',
  },
  greetings: {
    'course-start':
      '¡Te doy la bienvenida al curso! Soy Sirvi, la mascota de Sirviendo Código. Para conocerte mejor, cuéntame qué esperas de este curso y dónde piensas aplicarlo: ¿para ti, para tu empresa u otra cosa?',
    'module-completed':
      '¡Enhorabuena por terminar «{module}»! ¿Qué es lo que mejor te ha funcionado de este módulo?',
    'open-conversation':
      '¡Hola! Soy Sirvi. Cuéntame lo que quieras sobre el curso: lo que te gusta, lo que te cuesta o lo que cambiarías.',
  },
} as const
