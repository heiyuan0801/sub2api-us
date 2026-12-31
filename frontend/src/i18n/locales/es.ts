// Public-facing Spanish. Untranslated admin screens fall back to English.
import festival from './festival/es'

export default {
  publicSite: {
    nav: {
      homeLabel: 'Inicio de {siteName}',
      mainNavigation: 'Navegación principal',
      console: 'Consola',
      models: 'Modelos',
      subscriptions: 'Suscripciones',
      quickStart: 'Inicio rápido',
      helpCenter: 'Centro de ayuda',
      apiDocs: 'Documentación API',
      enterConsole: 'Abrir consola',
      login: 'Iniciar sesión',
      register: 'Registrarse',
      lightMode: 'Cambiar a modo claro',
      darkMode: 'Cambiar a modo oscuro',
      openNavigation: 'Abrir navegación',
      closeNavigation: 'Cerrar navegación',
      switchLanguage: 'Cambiar idioma: {language}'
    },
    footer: {
      subtitle: 'Conecta modelos de IA mediante una API unificada con gestión de claves y seguimiento de uso para desarrolladores y equipos.',
      help: 'Ayuda',
      platform: 'Plataforma',
      agreements: 'Legal',
      contact: 'Contacto',
      usage: 'Consultar uso',
      copyright: '© {year} {siteName}. Todos los derechos reservados.',
      notice: 'Usa los servicios de IA de forma responsable y cumple las leyes locales y los términos del servicio.'
    },
    auth: {
      thirdPartyTitle: 'Continuar con otra cuenta',
      thirdPartyHint: 'Autorización segura mediante tu proveedor',
      welcomeDescription: 'Una sola cuenta para tu espacio de IA. Administra claves, revisa el uso y conéctate a múltiples modelos.',
      recoveryTitle: 'Recupera el acceso a tu cuenta',
      recoveryDescription: 'Verifica tu identidad con tu correo vinculado y define una nueva contraseña para volver a iniciar sesión.',
      passwordTab: 'Contraseña',
      passkeyTab: 'Clave de acceso',
      loginMethod: 'Elige un método de inicio de sesión',
      passkeyDescription: 'Inicia sesión con una clave de acceso vinculada usando tu huella, rostro o bloqueo del dispositivo.',
      registrationClosed: 'Registro cerrado',
      securityHint: 'Mantén seguros tu cuenta y tus credenciales de acceso',
      loginEyebrow: 'INICIAR SESIÓN',
      registerEyebrow: 'REGISTRARSE',
      recoveryEyebrow: 'RESTABLECER CONTRASEÑA',
      or: 'o',
      hidePassword: 'Ocultar contraseña',
      showPassword: 'Mostrar contraseña',
      loginHeading: 'Accede a tu cuenta',
      loginSocialSubtitle: 'Elige una cuenta externa o continúa con tu correo y contraseña.',
      loginEmailSubtitle: 'Inicia sesión con tu correo y contraseña.',
      loginSubmit: 'Iniciar sesión',
      registerHeading: 'Crea tu cuenta',
      registerSocialSubtitle: 'Elige una cuenta externa o regístrate con tu correo.',
      registerEmailSubtitle: 'Crea tu cuenta con tu correo electrónico.',
      registerOAuthOnlySubtitle: 'Regístrate usando un proveedor de inicio de sesión externo.',
      registerOAuthOnlyNotice: 'El registro directo con correo y contraseña está desactivado. Elige un proveedor externo para crear tu cuenta.',
      registerOAuthOnlyNoProviders: 'El registro solo mediante proveedores externos está activado, pero no hay ninguno disponible en este momento. Contacta con el administrador.',
      registerSubmit: 'Crear cuenta',
      forgotHeading: 'Recuperar contraseña',
      forgotSubtitle: 'Usa el correo vinculado a tu cuenta para restablecer tu contraseña.',
      forgotSubmit: 'Enviar correo de recuperación'
    },
    market: {
      home: 'Inicio',
      heading: 'Mercado de modelos',
      homeTitle: 'Una API para múltiples modelos de IA',
      explore: 'Explorar modelos',
      featured: 'Modelos destacados',
      featuredDescription: 'Compara modelos y precios entre los grupos disponibles.',
      overview: 'Modelos por proveedor',
      overviewDescription: 'Explora los proveedores disponibles en el catálogo de modelos.',
      availableModels: 'Modelos disponibles',
      providers: 'Proveedores',
      groups: 'Grupos disponibles',
      search: 'Buscar modelos, proveedores o grupos',
      type: 'Tipo de cobro',
      allTypes: 'Todos los tipos',
      text: 'Token',
      images: 'Imagen',
      video: 'Video',
      sort: 'Ordenar por',
      defaultSort: 'Tarifa de grupo',
      latest: 'Añadidos recientemente',
      byName: 'Nombre del modelo',
      byInputPrice: 'Precio de entrada más bajo',
      byOutputPrice: 'Precio de salida más bajo',
      bySavings: 'Mayor ahorro',
      input: 'Precio de entrada',
      output: 'Precio de salida',
      cache: 'Precio de lectura de caché',
      billing: 'Modo de cobro',
      details: 'Ver detalles',
      priceNote: 'Las tarjetas muestran precios base del grupo listado. Abre los detalles para ver otros grupos y reglas completas.',
      offerCount: '{count} ofertas de grupo',
      comparisonPriceNote: 'Los precios mostrados corresponden a horario estándar. Selecciona un modelo para ver las reglas completas.',
      unitPrice: 'Precio unitario',
      originalPrice: 'Precio original',
      discountedPrice: 'Precio con descuento',
      appliedPrice: 'Tu precio',
      scrollPrices: 'Desliza horizontalmente para ver todos los precios'
    },
    modelDetail: {
      provider: 'Proveedor',
      availableGroups: 'Grupos disponibles',
      apiDescription: 'Copia el ID del modelo y el endpoint para conectar tu cliente.',
      overviewTitle: 'Resumen del modelo',
      overviewIntro: 'Selecciona un grupo para consultar sus precios y reglas de facturación.',
      pricingSummary: 'Precios base',
      pricingSummaryHint: 'Precios base del grupo seleccionado en horario estándar. Consulta abajo las reglas completas.',
      fullPricing: 'Reglas completas de facturación',
      pricingUnavailable: 'Precios no disponibles',
      perMillionTokens: '/ 1M tokens',
      requestUnitPrice: 'Precio por solicitud',
      groupInformation: 'Información del grupo',
      overview: 'Resumen',
      performance: 'Rendimiento',
      api: 'API',
      apiBase: 'URL base de la API',
      modelId: 'ID del modelo',
      dynamicBilling: 'Precio dinámico',
      copy: 'Copiar {item}'
    },
    modelPage: {
      breadcrumbLabel: 'Ruta de navegación',
      breadcrumbPricing: 'Precios de modelos de IA',
      heading: 'Precios y Gateway API de {model}',
      saveVsOfficial: 'Ahorra {percent}% vs. oficial',
      seoTitle: 'Precios API de {model}',
      seoTitleWithSavings: 'Precios API de {model} — Ahorra {percent}% vs. oficial',
      seoDescription: 'Accede a {model} ({provider}) mediante un gateway API unificado con precios transparentes por token, métricas de latencia en vivo y claves API al instante.',
      seoDescriptionWithPrice: 'Accede a {model} ({provider}) desde {input}/1M de entrada y {output}/1M de salida por gateway API unificado. Métricas TTFT/TPS en vivo y cero retención de datos.',
      seoDescriptionWithSavings: 'Accede a {model} ({provider}) y ahorra {percent}% frente al precio oficial — desde {input}/1M de entrada y {output}/1M de salida.',
      subtitle: 'Compara tarifas oficiales y con descuento de {provider}, grupos de enrutamiento disponibles, latencia en tiempo real y configuración API lista para usar para {model}.',
      ctaPlayground: 'Probar en Playground',
      ctaGetKey: 'Obtener clave API',
      ctaQuickstart: 'Guía de inicio rápido',
      pricingSectionTitle: 'Precios y ofertas por grupo',
      offersTableTitle: 'Todas las ofertas de grupo disponibles',
      offersTableHint: 'Compara las tarifas efectivas de todos los grupos de enrutamiento con {model}.',
      performanceSectionTitle: 'Rendimiento y disponibilidad en vivo',
      apiSectionTitle: 'Configuración rápida de API',
      apiSectionSubtitle: 'Usa esta URL base del gateway y el ID del modelo en OpenAI SDK, Anthropic SDK, Claude Code, Codex CLI o Cursor.',
      curlExampleLabel: 'Ejemplo cURL',
      copyCurl: 'Copiar cURL',
      relatedTitle: 'Modelos de IA relacionados',
      relatedSubtitle: 'Compara precios y rendimiento en vivo de otros modelos en {siteName}.',
      notFoundTitle: 'Modelo no encontrado',
      notFoundDescription: 'No encontramos "{model}" en el catálogo público. Puede haber cambiado de nombre, haberse retirado o requerir inicio de sesión.',
      backToCatalog: 'Ver todos los modelos de IA',
      backToHome: 'Volver al inicio',
      loadErrorTitle: 'No se pudieron cargar los precios del modelo',
      loadErrorDescription: 'No se pudo conectar con el catálogo de modelos en este momento. Inténtalo de nuevo.',
      pageLink: 'Página de precios',
      openDedicatedPage: 'Abrir página dedicada de precios de {model}'
    },
    performance: {
      range: 'Rango de tiempo',
      ranges: {
        '24h': 'Últimas 24 horas',
        '7d': 'Últimos 7 días',
        '30d': 'Últimos 30 días'
      },
      autoRefresh: 'Actualización automática',
      refresh: 'Actualizar ahora',
      updatedAt: 'Actualizado a las {time}',
      allGroups: 'Todos los grupos',
      group: 'Grupo',
      tps: 'TPS',
      tpsHint: 'Tokens de salida por segundo',
      averageLatency: 'Latencia promedio',
      latencyHint: 'Desde el inicio de la solicitud hasta completar la respuesta',
      successRate: 'Tasa de éxito',
      successRateHint: 'Dentro del rango y grupo seleccionados',
      averageTtft: 'Tiempo promedio al primer token',
      groupTitle: 'Rendimiento por grupo',
      groupDescription: 'Latencia promedio, TTFT, TPS y tasa de éxito',
      latencyTitle: 'Tendencia de latencia ({range})',
      latencyDescription: 'Tiempo promedio al primer token',
      availabilityTitle: 'Disponibilidad ({range})',
      availabilityDescription: 'La tasa de éxito excluye errores ignorados por la configuración del monitor e incluye el intervalo actual.',
      incidents: '{count} intervalos afectados',
      failures: '{count} solicitudes fallidas',
      abnormal: 'Intervalo afectado',
      noData: 'Sin datos',
      loading: 'Cargando datos de rendimiento…',
      loadError: 'No se pudieron cargar los datos de rendimiento',
      retry: 'Reintentar'
    },
    models: {
      filter: 'Filtrar',
      searchLabel: 'Buscar modelos',
      searchPlaceholder: 'Buscar modelos...',
      title: 'Modelos',
      subtitle: 'Descubre, compara y elige el modelo de IA ideal para tu proyecto',
      priceDescription: 'Notas de precios',
      allProviders: 'Todos los proveedores',
      modelCount: '{count} modelos',
      groupCount: '{count} grupos',
      exportCsv: 'Exportar CSV',
      exportCsvLabel: 'Exportar modelos actuales como CSV',
      rate: 'Tarifa',
      viewMode: 'Vista de modelos',
      cardView: 'Vista de tarjetas',
      tableView: 'Vista de tabla',
      clearFilters: 'Limpiar filtros',
      copyName: 'Copiar nombre del modelo',
      copyNameLabel: 'Copiar el nombre del modelo {model}',
      priceDetails: 'Ver detalles de precios',
      priceDetailsLabel: 'Ver detalles de precios de {model}',
      mediaPriceLabel: 'Precio unitario en periodo estándar',
      tokenPriceLabel: 'Precios de entrada y salida por millón de tokens en periodo estándar',
      tieredPricing: 'Precios por niveles',
      timePricing: 'Precios por horario',
      subscription: 'Suscripción',
      exclusive: 'Exclusivo',
      priceNote: 'Las tarjetas muestran precios base en horario estándar. Selecciona un modelo para ver caché, niveles y horarios.',
      filterModels: 'Filtrar modelos',
      closeFilters: 'Cerrar filtros',
      provider: 'Proveedor',
      group: 'Grupo',
      allGroups: 'Todos los grupos',
      baseContextPrice: 'Este grupo usa tarifa base de contexto.',
      allRates: 'Todas las tarifas',
      resetFilters: 'Restablecer filtros',
      showModels: 'Ver {count} modelos',
      modelDetails: 'Detalles del modelo',
      closeDetails: 'Cerrar detalles del modelo',
      imageBilling: 'Por imagen',
      videoBilling: 'Cobro de video',
      requestBilling: 'Por solicitud',
      tokenBilling: 'Por uso',
      inputLabel: 'Entrada ',
      outputLabel: 'Salida ',
      csv: {
        provider: 'Proveedor',
        model: 'Modelo',
        group: 'Grupo',
        billingMode: 'Modo de cobro',
        effectiveRate: 'Tarifa efectiva',
        inputPrice: 'Precio entrada canal USD/token',
        outputPrice: 'Precio salida canal USD/token',
        cacheWritePrice: 'Precio escritura caché canal USD/token',
        cacheReadPrice: 'Precio lectura caché canal USD/token',
        requestPrice: 'Precio por solicitud canal USD',
        pricing: 'JSON completo de precios del canal',
        longContextBasis: 'Base de precios de contexto largo',
        timePricing: 'JSON de precios por horario',
        peakPricing: 'JSON de precios en hora pico',
        officialPricing: 'JSON de precios oficiales de referencia'
      }
    },
    subscriptionPlans: {
      documentTitle: 'Planes de Suscripción',
      eyebrow: 'Suscripciones',
      heading: 'Planes de Suscripción y Modelos Incluidos',
      subtitle: 'Elige un plan mensual o de ventana móvil para la API de IA y revisa cada modelo incluido junto con su tarifa efectiva de consumo.',
      plansCountBadge: '{count} planes',
      modelsCountBadge: '{count} modelos',
      browsePaygCta: 'Modelos de pago por uso',
      manageSubscriptionsCta: 'Mis suscripciones',
      getStartedCta: 'Empezar gratis',
      loadErrorTitle: 'No se pudieron cargar los planes de suscripción',
      loadErrorDescription: 'Revisa tu conexión e inténtalo de nuevo.',
      retry: 'Reintentar',
      emptyTitle: 'Aún no hay planes de suscripción disponibles',
      emptyDescription: 'Estamos configurando los planes de suscripción. Mientras tanto puedes explorar los modelos de pago por uso y sus precios por token.',
      disabledTitle: 'Las suscripciones están desactivadas',
      disabledDescription: 'El acceso por pago por uso está disponible con recarga inmediata de saldo.',
      offBadge: '{percent}% DTO.',
      approxCny: '≈ ¥{amount}',
      validityDay: '{count} día',
      validityDays: '{count} días',
      validityWeek: 'semana',
      validityMonth: 'mes',
      validityYear: 'año',
      quotaHeading: 'Cuotas y tarifas',
      rollingWindowLabel: 'Ventana móvil',
      rollingWindowValue: '{limit} / {hours}h',
      dailyLimitLabel: 'Límite diario',
      weeklyLimitLabel: 'Límite semanal',
      monthlyLimitLabel: 'Límite mensual',
      unlimitedQuota: 'Ilimitado',
      deductionRateLabel: 'Factor de grupo',
      peakRateBadge: 'Hora pico ×{rate} ({start}–{end})',
      extraUsageBadge: 'Uso extra con saldo',
      autoRenewBadge: 'Renovación automática',
      multiModelBadge: 'Pool multimodelo',
      includedModelsHeading: 'Modelos incluidos ({count})',
      viewModelPricing: 'Ver tarifas',
      moreModels: '+{count} más',
      modelsByGroupFallback: 'Incluye todos los modelos activos enrutados a este grupo de suscripción.',
      subscribeNowCta: 'Suscribirse ahora',
      signUpToSubscribeCta: 'Registrarse y suscribirse',
      contactToSubscribeCta: 'Contactar soporte',
      matrixHeading: 'Modelos Incluidos y Tarifas de Consumo',
      matrixSubtitle: 'Cada llamada API se descuenta de tu cuota de suscripción con las tarifas efectivas indicadas abajo. Compáralas con los precios oficiales.',
      allPlansTab: 'Todos los planes',
      searchPlaceholder: 'Buscar modelos, proveedores o planes...',
      searchLabel: 'Buscar modelos incluidos',
      allProviders: 'Todos los proveedores',
      clearFilters: 'Limpiar filtros',
      colModel: 'Modelo',
      colProvider: 'Proveedor',
      colPlans: 'Plan',
      colSubscriptionRate: 'Tarifa de suscripción',
      colOfficialPrice: 'Referencia oficial',
      colSavings: 'Ahorro',
      inputShort: 'Ent.',
      outputShort: 'Sal.',
      cacheShort: 'Caché',
      perMillionUnit: '/ 1M',
      saveBadge: '-{percent}%',
      noMatchingModelsTitle: 'Ningún modelo coincide con tu filtro',
      noMatchingModelsDesc: 'Prueba borrando la búsqueda o seleccionando otro plan o proveedor.',
      matrixFootNote: 'La cuota de suscripción se calcula en USD aplicando el factor de grupo y los precios por modelo configurados. Los precios oficiales son de referencia.'
    }
  },
  publicHome: {
    documentTitle: 'Inicio',
    siteSubtitle: 'Plataforma Gateway de API de IA',
    announcement: {
      newModel: 'Nuevo modelo',
      label: 'Explorar el nuevo modelo {model}',
      unifiedApi: 'Una sola API',
      simplifyDevelopment: 'Crea aplicaciones de IA con facilidad'
    },
    hero: {
      title: 'Solo una API',
      subtitle: 'Conéctate a los principales modelos del mundo',
      description: 'Accede a los mejores modelos de IA con una sola API. Dedica menos tiempo a integraciones y más a construir tus ideas.'
    },
    actions: {
      dashboard: 'Abrir consola',
      getStarted: 'Comenzar',
      documentation: 'Documentación'
    },
    getStarted: {
      title: 'Empieza con {siteName}',
      description: 'Crea una clave API para llamar a tus modelos desde tu aplicación.'
    },
    services: {
      eyebrow: 'Pensado para desarrolladores',
      title: 'Todo lo que necesitas para construir',
      description: 'Desde el acceso a modelos hasta el control de uso para cada proyecto',
      unifiedApi: {
        title: 'Acceso API unificado',
        description: 'Conecta proveedores mediante una sola pasarela usando formatos API conocidos y menos código.'
      },
      modelSelection: {
        title: 'Selección flexible de modelos',
        description: 'Elige los modelos disponibles para tu cuenta en chat, programación y tareas creativas.'
      },
      usage: {
        title: 'Uso de un vistazo',
        description: 'Consulta solicitudes, consumo de tokens y costos detallados en tu consola.'
      },
      costs: {
        title: 'Costos claros y controlables',
        description: 'Planifica tus llamadas según las tarifas por modelo, el uso real y la cuota de tu cuenta.'
      },
      keys: {
        title: 'Claves API dedicadas',
        description: 'Crea y administra claves API con permisos y cuotas para controlar el acceso de cada app.'
      },
      multimodal: {
        title: 'Experiencias multimodales',
        description: 'Integra texto, imágenes y otras capacidades compatibles en tus productos.'
      }
    },
    quickstart: {
      eyebrow: 'Inicio rápido',
      title: 'Conecta en pocas líneas de código',
      description: 'Mantén tu flujo de trabajo y añade IA a tu aplicación en tres pasos',
      dashboard: {
        title: 'Abre tu consola',
        description: 'Consulta tu cuenta y empieza a gestionar tus servicios de IA.'
      },
      register: {
        title: 'Crea tu cuenta',
        description: 'Regístrate para gestionar tus modelos y solicitudes en la consola.'
      },
      login: {
        title: 'Inicia sesión',
        description: 'Inicia sesión para gestionar tus modelos y solicitudes en la consola.'
      },
      createKey: {
        title: 'Crea una clave API',
        description: 'Genera una clave dedicada y configura sus permisos y cuota.'
      },
      connectApp: {
        title: 'Conecta tu aplicación',
        description: 'Configura el endpoint y tu clave, y elige un modelo disponible para tu cuenta.'
      },
      apiEndpoint: 'Endpoint API',
      copyEndpoint: 'Copiar endpoint API'
    },
    examples: {
      protocolsLabel: 'Ejemplos de protocolos API',
      protocols: {
        chat: 'Chat',
        responses: 'Responses',
        claude: 'Claude',
        gemini: 'Gemini'
      },
      request: 'SOLICITUD',
      response: 'RESPUESTA',
      copy: 'Copiar',
      copied: 'Copiado',
      copyRequest: 'Copiar ejemplo de solicitud',
      requestCopied: 'Ejemplo de solicitud copiado',
      requestLabel: 'Formato de solicitud de ejemplo',
      responseLabel: 'Formato de respuesta de ejemplo',
      example: 'Ejemplo',
      note: 'Solo formato de ejemplo. Reemplaza la clave y el ID del modelo por los tuyos.',
      prompt: '¡Hola!',
      reply: '¡Hola! ¿En qué puedo ayudarte hoy?'
    },
    applications: {
      eyebrow: 'Hecho para tus ideas',
      title: 'Una plataforma, infinitas posibilidades',
      description: 'Explora casos de uso desde el trabajo diario hasta tu próximo producto',
      chat: {
        title: 'Conversaciones con IA',
        description: 'Crea asistentes, soporte al cliente y herramientas de conocimiento con diálogo natural.'
      },
      coding: {
        title: 'Desarrollo de software',
        description: 'Genera, analiza y depura código para acelerar tu equipo.'
      },
      writing: {
        title: 'Creación de contenido',
        description: 'Pasa de ideas a borradores con ayuda para redactar, traducir y organizar textos.'
      },
      images: {
        title: 'Generación de imágenes',
        description: 'Transforma ideas en contenido visual con los modelos de imagen disponibles.'
      },
      analysis: {
        title: 'Análisis de datos',
        description: 'Resume información compleja, extrae detalles clave e interpreta tus datos.'
      }
    },
    capabilities: {
      label: 'Capacidades de la plataforma',
      unifiedApi: {
        title: 'Una sola conexión',
        description: 'Compatible con los principales protocolos API'
      },
      models: {
        title: 'Tu elección',
        description: 'Elige los modelos adecuados para tus necesidades'
      },
      usage: {
        title: 'Uso transparente',
        description: 'Visualiza tus solicitudes y costos'
      },
      control: {
        title: 'Control total',
        description: 'Gestiona claves y cuotas en un solo lugar'
      }
    }
  },
  modelPlaza: {
    title: 'Plaza de modelos',
    description: 'Explora modelos disponibles y tarifas por grupo',
    loading: 'Cargando...',
    empty: 'No hay grupos para mostrar',
    loadFailed: 'No se pudo cargar la plaza de modelos',
    noSearchResult: 'No hay modelos coincidentes',
    anonymousHint: 'Mostrando modelos públicos. Modelos insignia adicionales, grupos exclusivos y tarifas personales pueden estar disponibles tras iniciar sesión.',
    filters: {
      platformLabel: 'Plataforma',
      groupLabel: 'Grupo',
      allGroups: 'Todos los grupos',
      rateLabel: 'Tarifa',
      allRates: 'Todas las tarifas',
      modelLabel: 'Modelo',
      searchPlaceholder: 'Buscar modelos',
      all: 'Todos',
      resetFilters: 'Restablecer filtros',
      clearFilters: 'Limpiar filtros',
      autoRelaxedHint: 'El filtro en conflicto se restableció automáticamente a Todos'
    },
    badges: {
      exclusive: 'Exclusivo',
      subscription: 'Suscripción'
    },
    detail: {
      noModels: 'No hay modelos configurados en este grupo',
      noPricing: 'Tarifas no configuradas',
      peakNote: 'Hora pico {window}: multiplicador ×{multiplier}',
      independentRateItemImage: 'Imagen ×{multiplier}',
      independentRateItemVideo: 'Vídeo ×{multiplier}',
      independentRateItemTool: 'Herramientas ×{multiplier}',
      independentRateNote: 'Tarifa de facturación independiente: {items} (multiplicador fijo; no hereda la tarifa del grupo ni la personal)',
      longContextDisabledNote: 'El precio escalonado por contexto largo está desactivado en este grupo: las solicitudes por encima del umbral se cobran a tarifa base; los niveles oficiales son solo referencia'
    },
    table: {
      model: 'Modelo',
      input: 'Entrada',
      output: 'Salida',
      cache: 'Caché',
      cacheWrite: 'Escritura',
      cacheRead: 'Lectura',
      cacheWriteShort: 'E',
      cacheReadShort: 'L',
      tierHint: 'Toda la solicitud se cobra según el nivel correspondiente al contexto total (entrada + escritura de caché + lectura de caché)',
      tierHintMarginal: 'Solo la parte que supera el umbral se cobra en este nivel; la salida no cambia',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: 'Cuando el nivel de razonamiento reenviado es {effort}, el costo y la cuota se multiplican por {multiplier}. Los niveles sin configurar usan 1×',
      marginalBadge: 'niveles solo excedente',
      timePricingHint: 'Las solicitudes en esta franja ({timezone}) se facturan a {rate}x (tarifa {base} × multiplicador de franja {multiplier})',
      timePricingHintWeekdays: 'Solo en días laborables (lun–vie), las solicitudes en esta franja ({timezone}) se facturan a {rate}x (tarifa {base} × multiplicador de franja {multiplier}); los fines de semana aplican tarifa estándar',
      timePricingHintPeak: '; esta tarifa excluye la hora pico — cuando coincide con {window}, el tramo solapado se multiplica además por ×{multiplier}',
      timePricingRowHint: 'Las solicitudes en esta franja ({timezone}) se facturan según esta fila',
      timePricingRowHintWeekdays: 'Solo en días laborables (lun–vie), las solicitudes en esta franja ({timezone}) usan esta fila; los fines de semana aplican tarifas estándar',
      timePricingRowHintPeak: '; los precios de esta fila excluyen la hora pico — cuando coincide con {window}, el tramo solapado se multiplica además por ×{multiplier}',
      timePricingPeak: 'Hora pico',
      timePricingWeekdays: 'Días laborables',
      timePricingRateHint: 'Tarifa efectiva {rate} × multiplicador de franja {multiplier}',
      paidPrice: 'Tu precio (con descuento)',
      officialPrice: 'Precio oficial',
      rate: 'Tarifa',
      unitPerMillion: '$ / 1M tokens',
      unitPerMillionCny: '¥ / 1M tokens',
      unitPerMillionNeutral: '/ 1M tokens',
      perUnitRequest: '/ solicitud',
      perUnitImage: '/ imagen',
      perUnitVideo: '/ s',
      perUnitPage: '/ página',
      perUnitMillionChars: '/ 1M caracteres',
      perUnitHour: '/ h',
      perRequest: 'Por solicitud',
      perImage: 'Por imagen',
      perVideo: 'Por segundo',
      perTool: 'Herramienta',
      billingLabel: 'ID de facturación',
      toolSearch: 'Búsqueda web e imágenes',
      toolFetch: 'Extracción web',
      toolOcr: 'OCR de documentos',
      toolTts: 'Síntesis de voz TTS',
      toolAsr: 'Reconocimiento de voz ASR',
      customReference: 'Personalizado',
      customReferenceHint: 'Este grupo tiene un precio personalizado para este modelo; la columna de referencia muestra tu precio base personalizado, mientras que los niveles de contexto largo siguen el ajuste oficial.',
      copyModelId: 'Copiar ID de modelo {model}'
    },
    nav: {
      login: 'Iniciar sesión',
      backToDashboard: 'Volver a la consola'
    }
  },
  pagination: {
    previous: 'Anterior',
    next: 'Siguiente'
  },
  common: {
    loading: 'Cargando...',
    submitting: 'Enviando...',
    justNow: 'justo ahora',
    peakRateTooltip: 'Tarifa pico: {window}',
    peakRateImageNote: '; los tokens de imagen facturados por token también se ven afectados; el cobro por imagen no cambia',
    save: 'Guardar',
    saved: 'Guardado correctamente',
    deleted: 'Eliminado correctamente',
    cancel: 'Cancelar',
    delete: 'Eliminar',
    edit: 'Editar',
    create: 'Crear',
    apply: 'Aplicar',
    clear: 'Limpiar',
    creating: 'Creando...',
    required: 'Obligatorio',
    sending: 'Enviando...',
    tryAgain: 'Inténtalo de nuevo',
    update: 'Actualizar',
    confirm: 'Confirmar',
    reset: 'Restablecer',
    search: 'Buscar',
    filter: 'Filtrar',
    export: 'Exportar',
    import: 'Importar',
    actions: 'Acciones',
    status: 'Estado',
    name: 'Nombre',
    email: 'Correo electrónico',
    password: 'Contraseña',
    submit: 'Enviar',
    back: 'Volver',
    next: 'Siguiente',
    yes: 'Sí',
    no: 'No',
    all: 'Todos',
    none: 'Ninguno',
    selectAll: 'Seleccionar todo',
    noData: 'Sin datos',
    expand: 'Expandir',
    collapse: 'Contraer',
    success: 'Éxito',
    error: 'Error',
    critical: 'Crítico',
    warning: 'Advertencia',
    info: 'Información',
    active: 'Activo',
    inactive: 'Inactivo',
    more: 'Más',
    close: 'Cerrar',
    toggleMenu: 'Alternar menú',
    userMenu: 'Menú de usuario',
    pageNotFound: 'Página no encontrada',
    enabled: 'Activado',
    disabled: 'Desactivado',
    total: 'Total',
    balance: 'Saldo',
    availableBalance: 'Saldo disponible',
    frozenBalance: 'Saldo congelado',
    totalBalance: 'Saldo total',
    available: 'Disponible',
    copiedToClipboard: 'Copiado al portapapeles',
    copied: 'Copiado',
    copyFailed: 'Error al copiar',
    verifying: 'Verificando...',
    processing: 'Procesando...',
    contactSupport: 'Contactar soporte',
    add: 'Añadir',
    invalidEmail: 'Introduce un correo electrónico válido',
    optional: 'opcional',
    selectOption: 'Selecciona una opción',
    "selectKeyboardHint": "↑↓ elegir · Enter confirmar · Esc cerrar",
    "sortAscending": "Ascendente",
    "sortDescending": "Descendente",
    "todayUsed": "Uso de hoy",
    "quickRecharge": {
      "heading": "Acciones rápidas",
      "online": "Recargar",
      "redeemCode": "Canjear código",
      "billing": "Pedidos",
    },
    searchPlaceholder: 'Buscar...',
    noOptionsFound: 'No se encontraron opciones',
    noGroupsAvailable: 'No hay grupos disponibles',
    unknownError: 'Ocurrió un error desconocido',
    saving: 'Guardando...',
    selectedCount: '({count} seleccionados)',
    refresh: 'Actualizar',
    autoRefresh: {
      title: 'Actualización automática',
      enable: 'Activar actualización automática',
      countdown: 'Actualización automática: {seconds}s',
      seconds: '{n} segundos'
    },
    view: 'Ver',
    settings: 'Configuración',
    chooseFile: 'Elegir archivo',
    upload: 'Subir',
    remove: 'Quitar',
    noFileSelected: 'Ningún archivo seleccionado',
    selectedFile: 'Seleccionado: {name}',
    fileReadFailed: 'No se pudo leer el archivo',
    selectImageFile: 'Selecciona un archivo de imagen',
    fileTooLargeKb: 'Archivo demasiado grande ({size} KB), máximo {max} KB',
    copy: 'Copiar',
    notAvailable: 'N/D',
    now: 'Ahora',
    today: 'Hoy',
    tomorrow: 'Mañana',
    unknown: 'Desconocido',
    minutes: 'min',
    time: {
      never: 'Nunca',
      justNow: 'Justo ahora',
      minutesAgo: 'hace {n} min',
      hoursAgo: 'hace {n} h',
      daysAgo: 'hace {n} d',
      countdown: {
        daysHours: '{d}d {h}h',
        hoursMinutes: '{h}h {m}m',
        minutes: '{m}m',
        withSuffix: '{time} para restablecer'
      }
    }
  },
  docs: {
    title: 'Documentación',
    adminTitle: 'Gestión de documentación',
    console: 'Consola',
    categories: 'Categorías',
    onThisPage: 'En esta página',
    search: 'Buscar docs',
    searchPlaceholder: 'Buscar en toda la documentación',
    searchHint: 'Busca títulos, texto de artículos y ejemplos de código.',
    noResults: 'No se encontraron documentos',
    notFound: 'Este documento no está disponible',
    empty: 'Aún no hay documentos publicados',
    unavailable: 'Este modo del sitio restringe el acceso a la documentación',
    loadFailed: 'No se pudo cargar la documentación',
    retry: 'Reintentar',
    back: 'Volver a la documentación',
    public: 'Público',
    authenticated: 'Usuarios autenticados',
    previous: 'Anterior',
    next: 'Siguiente',
    more: 'Seguir leyendo',
    copy: 'Copiar',
    copied: 'Copiado',
    copyFailed: 'Error al copiar',
    note: 'Nota',
    tip: 'Consejo',
    important: 'Importante',
    warning: 'Advertencia',
    caution: 'Precaución',
    articles: 'Artículos',
    categoryTranslateAll: 'Traducir todas las categorías',
    categoryI18nTitle: 'Nombres localizados de categoría',
    categoryI18nHint: 'Déjalo vacío para usar el nombre predeterminado.',
    categoryAutoTranslate: 'Traducir automáticamente',
    categoryTranslating: 'Traduciendo...',
    categoryTranslateProgress: 'Traduciendo categorías ({current}/{total})...',
    categoryTranslateSuccess: 'Traducciones completadas. Guarda para aplicar.',
    categoryTranslateFailed: 'No se pudieron traducir las categorías. Verifica la configuración de traducción.',
    categoryTranslateAllSuccess: 'Categorías traducidas: {translated} actualizadas, {skipped} omitidas.',
    categoryTranslateAllWithErrors: 'Categorías traducidas con errores: {translated} actualizadas, {skipped} omitidas, {failed} fallidas.',
    translation: {
      title: 'Traducciones del artículo',
      hint: 'Traduce el título, resumen, campos SEO y Markdown guardados con el proveedor de traducción configurado (Bilibili u OpenAI). Las traducciones se ejecutan en segundo plano y se publican con el artículo.',
      settings: 'Configuración de traducción',
      source: 'Idioma de origen',
      queue: 'Encolar traducciones',
      queueing: 'Encolando...',
      selectAll: 'Seleccionar todo',
      selectNone: 'Limpiar selección',
      missing: 'Sin traducir',
      queued: 'En cola',
      running: 'Traduciendo',
      ready: 'Lista',
      live: 'Publicada',
      stale: 'Origen actualizado',
      failed: 'Error',
      retrying: 'Reintentando',
      open: 'Ver traducción',
      statusFailed: 'No se pudo cargar el estado de las traducciones.',
      queuedToast: 'Trabajos de traducción encolados. Se ejecutarán en segundo plano.',
      availableLanguages: 'También disponible en'
    }
  },
  home: {
    viewOnGithub: 'Ver en GitHub',
    viewDocs: 'Ver documentación',
    docs: 'Docs',
    switchToLight: 'Cambiar a modo claro',
    switchToDark: 'Cambiar a modo oscuro',
    dashboard: 'Panel',
    login: 'Iniciar sesión',
    getStarted: 'Comenzar',
    goToDashboard: 'Ir al panel'
  },
  operations: {
    sourceQuestion: '¿Cómo nos conociste?',
    optional: 'Opcional',
    noSourceSelected: 'Prefiero no responder',
    sourceNote: 'Cuéntanos cómo llegaste aquí',
    sourceLabels: {
      google: 'Búsqueda en Google',
      bing: 'Búsqueda en Bing',
      friend: 'Recomendación de un amigo',
      blog_forum: 'Blog o foro técnico',
      other: 'Otro',
      unknown: 'Sin indicar'
    },
    notifications: 'Centro de notificaciones',
    notificationHistory: 'Todas las notificaciones',
    notificationPreferences: 'Notificaciones de grupos',
    notificationPreferencesHint: 'Elige de qué grupos deseas recibir avisos de lanzamiento, retiro y cambios de precios. Las notificaciones previas siguen disponibles.',
    subscribed: 'Suscrito',
    unsubscribed: 'Sin suscripción',
    noAvailableGroups: 'No hay grupos disponibles.',
    subscriptionGroup: 'Grupo de suscripción',
    standardBalanceGroup: 'Grupo de saldo estándar',
    notificationGroup: 'Grupo',
    groupPreferencesPartial: 'Algunos grupos no pudieron cargarse.',
    clearGroupFilter: 'Quitar filtro de grupo',
    kind: {
      price_increase: 'Subida de precio',
      price_decrease: 'Bajada de precio',
      new_plan: 'Nuevo plan',
      plan_unlisted: 'Plan retirado',
      new_group: 'Nuevo grupo',
      group_unlisted: 'Grupo retirado',
      system: 'Anuncio del sistema',
      activity: 'Evento'
    },
    unreadOnly: 'Solo no leídas',
    audienceModes: {
      all: 'Todos los usuarios',
      groups: 'Grupos seleccionados',
      users: 'Usuarios seleccionados'
    },
    selectGroups: 'Selecciona uno o más grupos',
    invalidAudience: 'Selecciona al menos un grupo o introduce IDs de usuario válidos.',
    linkedTarget: 'Grupo o plan vinculado',
    linkedPlan: 'Planes de suscripción',
    noLinkedTarget: 'Sin grupo o plan vinculado',
    selectStandardGroup: 'Selecciona un grupo de saldo estándar',
    openPlan: 'Ver plan de suscripción',
    openGroup: 'Ver grupo',
    groupUnavailable: 'Este grupo no está disponible actualmente.',
    standardRateMultiplier: 'Multiplicador de tarifa base',
    noNotifications: 'Sin notificaciones',
    planUnavailable: 'Este plan de suscripción no está disponible actualmente.',
    unreadCount: 'No leídas'
  },
  channelStatus: {
    websiteStatus: 'Estado del sitio',
    uptime: {
      up: 'Operativo',
      down: 'Error',
      maintenance: 'Mantenimiento',
      unknown: 'Desconocido'
    },
    opensInNewTab: '(se abre en una nueva pestaña)'
  },
  nav: {
    dashboard: 'Panel',
    emailBroadcasts: 'Difusiones por correo',
    apiKeys: 'Claves API',
    playground: 'Playground',
    playgroundDescription: 'Prueba modelos de IA en vivo con telemetría en streaming y ahorro estimado',
    teams: 'Equipos',
    teamsDescription: 'Comparte un saldo USD con límites de gasto por miembro y seguimiento de uso',
    usage: 'Uso',
    profile: 'Perfil',
    modelPlaza: 'Plaza de modelos',
    lightMode: 'Modo claro',
    language: 'Idioma',
    darkMode: 'Modo oscuro',
    collapse: 'Contraer',
    expand: 'Expandir',
    logout: 'Cerrar sesión',
    docs: 'Documentación',
    channelStatus: 'Estado de canales',
    recharge: 'Recargar',
    mySubscriptions: 'Mis suscripciones',
    sections: {
      overview: 'Resumen',
      resources: 'Recursos',
      operations: 'Operaciones',
      system: 'Sistema',
      workspace: 'Espacio de trabajo',
      services: 'Servicios',
      billing: 'Facturación y recompensas',
      account: 'Cuenta'
    }
  },
  errors: {
    pageNotFound: 'Página no encontrada',
    pageNotFoundDescription: 'La página que buscas no existe o se ha movido.',
    goBack: 'Volver',
    goToDashboard: 'Ir al panel',
    goToHome: 'Ir al inicio',
    needHelp: '¿Necesitas ayuda?',
    contactSupport: 'Contactar con soporte'
  },
  seo: {
    home: {
      title: 'Pasarela API Unificada para Claude, GPT y Gemini',
      description: 'Accede a Claude, GPT y Gemini mediante una API compatible con OpenAI y Anthropic. Funciona con Claude Code, Cursor y Codex CLI con tarifas con descuento y Cero Retención de Datos.'
    },
    market: {
      title: 'Precios de Modelos de IA y Comparativa de API',
      description: 'Compara los precios de tokens de entrada, salida y caché de los modelos de IA públicos. Inicia sesión para ver los modelos y tarifas disponibles para tu cuenta.'
    },
    plans: {
      title: 'Planes de Suscripción de API de IA y Modelos Incluidos',
      description: 'Compara planes de suscripción de API de IA, modelos incluidos, límites de ventana móvil y tarifas con descuento por modelo.'
    },
    docs: {
      title: 'Documentación de la API',
      description: 'Conéctate a la API unificada de IA, configura los SDK de OpenAI, Anthropic y Gemini, integra agentes de código y gestiona claves API.'
    },
    quickstart: {
      title: 'Guía de Inicio Rápido — Claude Code, Cursor y Codex CLI',
      description: 'Pasa de crear tu clave API a tu primera solicitud en streaming en minutos. Guías directas para Claude Code, Cursor, Codex CLI y SDKs.'
    },
    status: {
      title: 'Estado del Servicio',
      description: 'Consulta la disponibilidad en vivo de la pasarela API, el estado de preparación del ingress y la latencia de los endpoints.'
    },
    support: {
      title: 'Soporte y Centro de Ayuda',
      description: 'Obtén asistencia técnica y de facturación con diagnóstico por Request ID, documentación y canales de soporte.'
    },
    partners: {
      title: "Programa de Socios y Distribuidores — Pasarela API de IA Unificada",
      description: "Únete como distribuidor de API de IA, operador de canal o socio comunitario con enrutamiento multimodelo, monitoreo en vivo, Cero Retención de Datos y soporte dedicado."
    },
    terms: {
      title: 'Términos y Acuerdos del Cliente',
      description: 'Consulta los términos de servicio, políticas de uso aceptable y acuerdos legales que rigen el uso de la pasarela API.'
    },
    privacy: {
      title: 'Política de Privacidad y Cero Retención de Datos',
      description: 'Descubre cómo protegemos tu privacidad con Cero Retención de Datos para prompts y respuestas, metadatos mínimos de facturación y controles RGPD.'
    },
    refundPolicy: {
      title: 'Política de Reembolsos',
      description: 'Reglas claras para reembolsar créditos prepago no utilizados, solicitudes de autoservicio, requisitos y plazos de procesamiento.'
    },
    tokushoho: {
      title: 'Divulgación Legal Comercial de Japón (Tokushoho)',
      description: 'Divulgación comercial obligatoria conforme a la Ley de Transacciones Comerciales Específicas de Japón: operador, tarifas, pagos, entrega y reembolsos.'
    }
  },
  themeConfig: {
    title: 'Configuración del tema',
    description: 'Personaliza apariencia, paleta de color, radio, fuente y diseño.',
    openSettings: 'Configuración del tema',
    theme: 'Tema',
    appearance: 'Apariencia',
    modes: {
      system: 'Sistema',
      light: 'Claro',
      dark: 'Oscuro'
    },
    colorPreset: 'Paleta de color',
    presets: {
      default: 'Predeterminado',
      anthropic: 'Anthropic',
      roseGarden: 'Jardín de rosas',
      lakeView: 'Vista al lago',
      sunsetGlow: 'Atardecer',
      forestWhisper: 'Bosque',
      oceanBreeze: 'Brisa marina',
      lavenderDream: 'Lavanda',
      neutral: 'Neutro'
    },
    radius: 'Radio de bordes',
    radiusOptions: {
      none: '0',
      sm: 'SM',
      md: 'MD',
      lg: 'LG'
    },
    font: 'Fuente',
    fontOptions: {
      system: 'Sistema',
      sans: 'Sans',
      serif: 'Serif'
    },
    sidebarStyle: 'Estilo de barra lateral',
    sidebarVariants: {
      inset: 'Integrado',
      floating: 'Flotante',
      sidebar: 'Clásico'
    },
    reset: 'Restablecer valores'
  },
  "auth": {
    "defaultSubtitle": "Pasarela unificada de API de IA",
  },
  "commandPalette": {
    "placeholder": "Buscar páginas, acciones o rutas…",
    "currentPage": "Página actual",
    "groups": {
      "recent": "Visitadas recientemente",
      "navigation": "Navegación",
      "admin": "Administración",
      "quickActions": "Acciones rápidas",
    },
    "actions": {
      "toggleTheme": "Cambiar tema claro / oscuro",
      "toggleThemeDesc": "Alternar entre apariencia clara y oscura",
      "focusSearch": "Enfocar búsqueda de página",
      "focusSearchDesc": "Ir al campo de búsqueda de esta página",
    },
    "emptyHint": "Prueba un nombre de página, ruta o palabra clave (p. ej. claves, pedidos, tema)",
    "clearSearch": "Limpiar búsqueda",
    "shortcuts": {
      "palette": "Paleta",
      "theme": "Tema",
      "pageSearch": "Buscar en página",
      "navigate": "Navegar",
      "select": "Seleccionar",
      "close": "Cerrar",
    },
  },
  commandMenu: {
    title: 'Menú de comandos',
    placeholder: 'Buscar páginas o comandos...',
    empty: 'No se encontraron resultados.',
    groups: {
      navigation: 'Navegación',
      theme: 'Tema'
    },
    actions: {
      switchToLight: 'Cambiar a modo claro',
      switchToDark: 'Cambiar a modo oscuro',
      switchToSystem: 'Seguir tema del sistema',
      openThemeSettings: 'Abrir configuración del tema'
    },
    hints: {
      navigate: 'Navegar',
      select: 'Seleccionar',
      close: 'Cerrar'
    }
  },
  publicPortal: {
    nav: {
      quickstart: 'Inicio rápido',
      download: 'Descargar',
      serviceStatus: 'Estado del servicio',
      partners: "Socios",
      support: 'Soporte',
      terms: 'Términos del cliente',
      privacy: 'Política de privacidad',
      refundPolicy: 'Política de reembolsos',
      tokushoho: 'Aviso comercial (Japón)'
    },
    quickstart: {
      documentTitle: 'Guía de inicio rápido',
      eyebrow: 'Guía de incorporación',
      title: 'Desde los precios de modelos hasta tu primera solicitud en streaming',
      subtitle: 'Sigue estos seis pasos para consultar modelos y tarifas, recargar tu cuenta, crear una clave API, enviar una solicitud en streaming y verificar el uso con un Request ID rastreable.',
      primaryCtaAuthenticated: 'Abrir consola',
      primaryCtaRegister: 'Crear cuenta',
      primaryCtaLogin: 'Iniciar sesión',
      secondaryCtaModels: 'Explorar directorio de modelos',
      secondaryCtaDocs: 'Leer documentación',
      copyBaseUrl: 'Copiar Base URL',
      baseUrlCopied: 'Base URL copiada',
      firstRequestTitle: 'Primera solicitud en streaming',
      placeholdersHint: 'Marcadores: reemplaza YOUR_API_KEY por tu clave de consola y MODEL_ID por un modelo disponible en el directorio. No se inventan modelos ni precios.',
      stepsOutlineTitle: 'Pasos de integración',
      jumpToSnippet: 'Ir al ejemplo de solicitud',
      endpointsSummary: 'Endpoints compatibles: {openai} · {anthropic}',
      registrationDisabledBadge: 'Registro cerrado',
      paymentDisabledBadge: 'Solo código de canje',
      stepShort: {
        pricing: 'Modelos y precios',
        account: 'Cuenta',
        payment: 'Saldo y canje',
        apiKey: 'Clave API',
        stream: 'Primer streaming',
        usage: 'Uso y Request ID',
      },
      stepLabel: 'Paso {step}',
      steps: {
        pricing: {
          title: '1. Consulta precios y directorio de modelos',
          description: 'Revisa grupos disponibles, modos de cobro (token, solicitud, imagen o video) y tarifas antes de enviar tráfico.',
          actionModels: 'Abrir directorio de modelos',
          actionLoginModels: 'Inicia sesión para ver modelos',
          actionDocs: 'Abrir documentación',
          noteProtected: 'El acceso al directorio de modelos requiere iniciar sesión en este despliegue.'
        },
        account: {
          title: '2. Regístrate o inicia sesión',
          description: 'Crea tu cuenta o inicia sesión para gestionar claves, pagos y registros de uso. Revisa los acuerdos configurados antes de continuar.',
          actionRegister: 'Crear cuenta',
          actionLogin: 'Iniciar sesión',
          actionConsole: 'Ir al panel',
          actionTerms: 'Términos del cliente',
          registrationClosedNote: 'El registro público está cerrado en este despliegue; inicia sesión con una cuenta existente.'
        },
        payment: {
          title: '3. Añade saldo o activa un plan',
          description: 'Recarga saldo o adquiere un plan elegible con los métodos de pago configurados en este sitio.',
          actionPayment: 'Ir a pagos',
          actionRedeem: 'Canjear código de saldo',
          actionOrders: 'Ver mis pedidos',
          noteRedeemOnly: 'El pago en línea no está habilitado en este despliegue. Usa un código de canje o contacta a soporte.'
        },
        apiKey: {
          title: '4. Crea una clave API',
          description: 'Genera una clave API en tu consola y selecciona el grupo que incluya el modelo que deseas usar.',
          actionKeys: 'Crear clave API',
          tip: 'Mantén tus claves API en secreto en tu servidor o entorno local. Usa claves separadas por aplicación para gestionar cuotas o revocarlas de forma independiente.'
        },
        stream: {
          title: '5. Envía tu primera solicitud en streaming',
          description: 'Configura tu cliente compatible con OpenAI o Anthropic hacia la URL base del gateway con stream activado. Usa -i en curl para ver el encabezado X-Client-Request-ID.',
          baseUrlLabel: 'URL base del gateway',
          copySnippet: 'Copiar ejemplo',
          copied: 'Copiado',
          openaiTab: 'OpenAI Chat (Streaming)',
          anthropicTab: 'Anthropic Messages (Streaming)',
          curlNote: 'Reemplaza YOUR_API_KEY con tu clave de la consola y MODEL_ID con un modelo disponible en el directorio.'
        },
        usage: {
          title: '6. Verifica el uso y copia tu Request ID',
          description: 'Abre Uso en la consola para confirmar tokens, latencia y costo facturado. Copia el Request ID guardado de cualquier fila cuando necesites soporte.',
          actionUsage: 'Abrir registros de uso',
          actionKeyUsage: 'Consulta pública por clave',
          actionSupport: '¿Necesitas ayuda? Contactar soporte',
          requestIdNote: 'Las solicitudes HTTP estándar devuelven X-Client-Request-ID en la respuesta y lo guardan en Uso como client:<X-Client-Request-ID>. Los turnos WebSocket o tareas asíncronas pueden registrar un Request ID propio.'
        }
      },
      resourcesTitle: 'Recursos relacionados',
      resourcesSubtitle: 'Consulta el estado en vivo del gateway, revisa los términos configurados o contacta soporte con un Request ID.'
    },
    status: {
      documentTitle: 'Estado del servicio',
      eyebrow: 'Sonda de disponibilidad en vivo',
      title: 'Estado del servicio',
      subtitle: 'Disponibilidad en tiempo real mediante /ingress-ready en despliegues HA o /api/v1/status en despliegues individuales. Lo no observado figura abajo.',
      refresh: 'Comprobar ahora',
      openExternalMonitor: 'Abrir monitor de estado en vivo',
      checking: 'Comprobando...',
      probeTarget: 'Endpoint consultado',
      httpStatus: 'Estado HTTP',
      latency: 'Latencia de sonda',
      lastChecked: 'Última comprobación',
      notAvailable: 'N/D',
      scopeBadges: {
        haIngress: 'HA Edge Ingress',
        nodeStatus: 'Solo nodo de entrada'
      },
      states: {
        checking: {
          badge: 'Comprobando',
          title: 'Comprobando disponibilidad en vivo...',
          description: 'Consultando primero /ingress-ready y, si no aplica, /api/v1/status.'
        },
        ready: {
          badge: 'Listo'
        },
        readyIngress: {
          title: 'El ingreso HA está listo',
          description: 'El borde HA devolvió HTTP 200 ("ready") en /ingress-ready, cubriendo administración, inferencia estándar y Responses.'
        },
        readyNode: {
          title: 'El nodo de entrada está listo',
          description: 'El nodo de entrada devolvió HTTP 200 ("ready") en /api/v1/status (solo dependencias del nodo actual).'
        },
        notReady: {
          badge: 'No disponible'
        },
        notReadyIngress: {
          title: 'El ingreso HA reportó no disponible',
          description: 'El borde HA devolvió HTTP 503 ("unavailable") en /ingress-ready. Uno o más grupos de rutas principales no están disponibles.'
        },
        notReadyNode: {
          title: 'El nodo de entrada reportó no listo',
          description: 'El nodo devolvió HTTP 503 ("not_ready") en /api/v1/status. Puede haber dependencias caídas, mantenimiento o drenado activo.'
        },
        unobserved: {
          badge: 'No observado',
          title: 'La señal de disponibilidad no es observable públicamente',
          description: 'Ni /ingress-ready ni /api/v1/status devolvieron un estado reconocido (último HTTP {status}).'
        },
        timeout: {
          badge: 'Tiempo agotado',
          title: 'La comprobación de disponibilidad agotó el tiempo',
          description: 'El navegador no recibió respuesta a tiempo de /ingress-ready ni de /api/v1/status. Verifica tu conexión o reintenta.',
        },
        unreachable: {
          badge: 'Inaccesible',
          title: 'No se pudo contactar con los endpoints de estado',
          description: 'La solicitud del navegador falló o expiró. Puede deberse a un corte de red, bloqueo de proxy o caída del gateway.'
        }
      },
      fallbackTrace: 'Se probó /ingress-ready (HTTP {ingressStatus}); respaldo automático a /api/v1/status',
      fallbackTraceError: '/ingress-ready inaccesible; respaldo automático a /api/v1/status',
      probeBreakdownTitle: 'Detalle de comprobaciones en vivo',
      probeRows: {
        haIngressName: 'Disponibilidad de borde HA',
        nodeStatusName: 'Estado del nodo de entrada actual',
        notConfiguredFallback: 'No configurado (HTTP {status}), respaldo a nodo',
        skippedCovered: 'Cubierto por el borde HA',
        timeout: 'Tiempo agotado',
        failed: 'Error de conexión',
        unexpected: 'Respuesta inesperada (HTTP {status})',
      },
      notObservedTag: 'No observado',
      monitorAuthNote: 'Se requiere iniciar sesión para ver el Monitor de canales',
      nextStepsTitle: 'Accesos relacionados',
      scopeTitle: 'Qué se observa y qué no se observa',
      observedTitle: 'Observado en este momento',
      observedItems: {
        haIngress: 'Ingreso HA (/ingress-ready): sonda sin caché que cubre administración, inferencia estándar y rutas Responses.',
        nodeStatus: 'Estado de nodo (/api/v1/status): sonda sin caché de las dependencias (BD/Redis) y mantenimiento del nodo de entrada.'
      },
      unobservedTitle: 'No observado en esta página',
      unobservedItems: {
        history: 'No se registran ni muestran porcentajes históricos de uptime, SLA ni líneas de tiempo de incidentes.',
        upstreams: 'El estado individual de modelos o proveedores externos no se mide en estos endpoints.',
        regions: 'La latencia multirregión y los límites por cuenta no son observados aquí.'
      },
      channelMonitorCta: 'Abrir monitor de canales',
      modelPlazaCta: 'Ver precios de modelos',
      liveChannelsTitle: 'Estado en vivo de canales y modelos',
      liveChannelsSubtitle: 'Las sondas activas supervisan disponibilidad, latencia y las últimas 60 comprobaciones de grupos públicos y modelos principales. Haz clic en una fila para ver tendencias por modelo.',
      observedChannels: 'Sondas de canales y modelos: las comprobaciones activas supervisan conectividad, latencia y disponibilidad de 7/15/30 días en grupos públicos.',
      supportCta: 'Reportar un problema con un Request ID',
      quickstartCta: 'Volver al inicio rápido'
    },
    support: {
      documentTitle: 'Soporte',
      eyebrow: 'Soporte al cliente',
      title: 'Obtener ayuda y compartir un Request ID',
      subtitle: 'Proporciona preferentemente el Request ID persistido copiado desde Uso; si la solicitud falló antes de registrarse, incluye tanto X-Request-ID como X-Client-Request-ID.',
      contactTitle: 'Contacto de soporte configurado',
      contactConfiguredHint: 'Proporcionado por la configuración del operador de este sitio.',
      contactEmptyTitle: 'Aún no hay contacto público configurado',
      contactEmptyDescription: 'El administrador todavía no ha publicado información de contacto pública (contact_info). Consulta los anuncios de tu consola o a tu administrador.',
      copyContact: 'Copiar contacto',
      copied: 'Copiado',
      requestIdTitle: 'Cómo encontrar y copiar tu Request ID',
      requestIdSteps: {
        fromUsageTitle: 'Opción 1 — Copiar desde la página de Uso (Preferido)',
        fromUsageBody: 'Inicia sesión, abre Uso, localiza la llamada en la tabla y pulsa copiar en la columna Request ID (las llamadas HTTP estándar se guardan como client:<X-Client-Request-ID>).',
        fromHeaderTitle: 'Opción 2 — Si la solicitud falló, incluye X-Request-ID y X-Client-Request-ID',
        fromHeaderBody: 'Cuando una solicitud falla antes de aparecer en Uso, adjunta ambos encabezados HTTP (X-Request-ID y X-Client-Request-ID) para correlacionar los registros.'
      },
      openUsageCta: 'Abrir página de Uso',
      openKeyUsageCta: 'Consulta pública de clave',
      openStatusCta: 'Ver estado del servicio',
      helperTitle: 'Formateador de detalles para soporte',
      helperDescription: 'Pega un Request ID de Uso (o X-Request-ID y X-Client-Request-ID si falló), el modelo y una nota breve para copiar el resumen.',
      requestIdInputLabel: 'Request ID de Uso (o X-Client-Request-ID / X-Request-ID)',
      requestIdInputPlaceholder: 'ej. client:550e8400-e29b-41d4-a716-446655440000',
      modelInputLabel: 'Modelo (opcional)',
      modelInputPlaceholder: 'ej. gpt-4o / claude-sonnet-4-5',
      issueInputLabel: '¿Qué ocurrió? (opcional)',
      issueInputPlaceholder: 'Código HTTP, X-Request-ID (si falló), mensaje de error o interrupción',
      copySummary: 'Copiar resumen de soporte',
      summaryCopied: 'Resumen copiado',
      channelsLabel: 'Canales de contacto disponibles',
      operatorNoteLabel: 'Nota del operador',
      openLink: 'Abrir enlace',
      sendEmail: 'Enviar correo',
      selfServiceTitle: 'Herramientas de autoservicio',
      openDocsCta: 'Abrir documentación',
      openHelpCenterCta: 'Centro de ayuda',
      copyValue: 'Copiar',
      timeInputLabel: 'Hora del incidente (opcional)',
      timeInputPlaceholder: 'p. ej. 2026-12-01 14:30 UTC',
      fillCurrentTime: 'Usar hora actual',
      clearForm: 'Limpiar',
      copyFailed: 'Error al copiar; selecciona y copia el texto manualmente',
      copyOnlyNote: 'Esta herramienta solo prepara un resumen para copiar; no crea tickets ni envía mensajes automáticamente.',
      summaryPreviewLabel: 'Vista previa del resumen'
    },
    terms: {
      documentTitle: 'Términos y acuerdos del cliente',
      eyebrow: 'Políticas y acuerdos',
      title: 'Términos de servicio',
      subtitle: 'Términos legales vinculantes que rigen tu acceso y uso de {siteName}, incluyendo normas de uso, facturación, retención cero de datos, exenciones y cumplimiento.',
      updatedAt: 'Última actualización: {date}',
      openDocument: 'Leer documento',
      availableDocumentsTitle: 'Documentos de acuerdo completos',
      summaryTitle: 'Acuerdo vinculante al registrarte o utilizar la API',
      summaryBody: 'Al registrar una cuenta, iniciar sesión, adquirir créditos prepagos o suscripciones, o realizar llamadas a cualquier endpoint de {siteName}, aceptas quedar legalmente obligado por estos Términos de servicio junto con nuestra Política de privacidad y retención cero de datos y nuestra Política de reembolsos.',
      sections: {
        serviceAccount: {
          title: '1. Alcance del servicio y seguridad de la cuenta',
          body: '{siteName} opera una pasarela comercial de API de IA que ofrece compatibilidad multiprotocolo, medición en tiempo real y controles de acceso:',
          itemEligibility: 'Debes tener al menos 18 años (o la mayoría de edad legal en tu jurisdicción) y contar con autorización válida si actúas en nombre de una empresa u organización.',
          itemSecurity: 'Eres el único responsable de proteger tus credenciales de acceso, la autenticación en dos pasos (TOTP/Passkeys) y todas las claves API emitidas en tu cuenta, así como de revocar de inmediato cualquier clave comprometida.'
        },
        usageRules: {
          title: '2. Normas de uso del producto y conductas prohibidas',
          body: 'Todo el tráfico API cursado a través de {siteName} debe cumplir estrictamente la ley y el uso legítimo:',
          itemLawful: 'Utiliza el servicio únicamente con fines comerciales, de investigación o de desarrollo de software lícitos, cumpliendo todas las leyes locales e internacionales y normativas de control de exportaciones.',
          itemNoAbuse: 'Está estrictamente prohibido generar, distribuir o facilitar contenido ilegal, CSAM, violencia extrema, terrorismo, malware, phishing, fraude, vulneraciones de privacidad o infracciones de propiedad intelectual.',
          itemNoBypass: 'No eludas límites de tasa, concurrencia, topes de gasto, cuotas ni medición de consumo; no crees múltiples cuentas para abusar de créditos de prueba, no lances ataques DDoS ni pruebas de penetración no autorizadas, no realices ingeniería inversa de la pasarela ni revendas credenciales de forma abusiva.',
          itemUpstream: 'Todas las solicitudes deben cumplir también las políticas de uso aceptable y directrices de seguridad de los proveedores de modelos de IA subyacentes.'
        },
        billingRefunds: {
          title: '3. Facturación, créditos prepagos y reembolsos',
          body: '{siteName} ofrece medición transparente en tiempo real y facturación clara para todos los modelos publicados:',
          itemPricing: 'Las tarifas por millón de tokens (entrada, salida y caché) y por solicitud se publican abiertamente y se descuentan automáticamente al completarse cada llamada.',
          itemPayment: 'Los pagos en línea son procesados de forma segura por proveedores conformes con PCI o un Merchant of Record autorizado; los impuestos aplicables se informan al pagar y puedes descargar recibos de pago (Payment Receipts) en tu panel.',
          itemRefunds: 'La elegibilidad de reembolso por saldos prepagos no utilizados y cobros duplicados se rige exclusivamente por nuestra Política de reembolsos. Los créditos consumidos, bonificaciones promocionales y fondos asociados a infracciones no son reembolsables.',
          refundPolicyCta: 'Leer la Política de reembolsos completa'
        },
        privacyZdr: {
          title: '4. Privacidad de datos y retención cero de datos (ZDR)',
          body: '{siteName} está diseñado como una pasarela API de paso centrada en la privacidad:',
          itemZeroRetention: 'Los prompts de la API, instrucciones del sistema, llamadas a herramientas y respuestas generadas se transmiten en memoria, nunca se guardan en registros persistentes y nunca se utilizan para entrenar modelos de IA.',
          itemMetadata: 'Solo registramos metadatos operativos y de facturación mínimos sin contenido (marca temporal, modelo, conteo de tokens, coste en USD, estado HTTP, ID de solicitud y telemetría de seguridad transitoria), con exportación y eliminación autoservicio conforme al RGPD en tu Perfil.',
          privacyPolicyCta: 'Leer la Política de privacidad y ZDR completa'
        },
        disclaimers: {
          title: '5. Disponibilidad del servicio, exenciones y limitación de responsabilidad',
          body: 'Revisa los límites operativos, exenciones de garantía y topes de responsabilidad aplicables a {siteName}:',
          itemAsIs: 'La plataforma y todos sus endpoints API se proporcionan estrictamente «TAL CUAL» (AS IS) y «SEGÚN DISPONIBILIDAD» (AS AVAILABLE), sin garantías expresas, implícitas ni legales de comerciabilidad, idoneidad para un fin particular, no infracción ni funcionamiento ininterrumpido.',
          itemAiOutput: 'Los modelos de IA son probabilísticos y pueden generar resultados inexactos o no deseados. No garantizamos la exactitud, legalidad ni idoneidad de los resultados generados por IA; debes verificarlos de forma independiente antes de utilizarlos en producción o en ámbitos médicos, legales o financieros.',
          itemUpstreamOutage: 'No somos responsables de retrasos, límites de tasa, retirada de modelos, interrupciones de proveedores subyacentes, mantenimientos programados, fallos de red o eventos de fuerza mayor ajenos a nuestro control razonable.',
          itemLiabilityCap: 'En la máxima medida permitida por la ley, excluimos daños indirectos, incidentales, consecuentes o lucro cesante, y nuestra responsabilidad total acumulada no superará las tarifas efectivamente pagadas por ti durante los 12 meses previos a la reclamación (o 100 USD si no hubo pagos), o el mínimo permitido por la ley.'
        },
        userBreach: {
          title: '6. Incumplimiento del usuario, medidas de aplicación e indemnización',
          body: 'Para proteger la integridad de la plataforma y el cumplimiento de pagos, {siteName} aplica medidas estrictas ante incumplimientos:',
          itemEnforcement: 'Si detectamos o sospechamos razonablemente incumplimientos de estos Términos, abuso, actividad ilícita o fraude de pago, podremos limitar el tráfico, revocar claves API, congelar saldos bajo revisión o suspender/cancelar tu cuenta de inmediato y sin previo aviso, sin reembolso de los importes vinculados a la infracción.',
          itemChargeback: 'Iniciar una disputa de pago o contracargo (chargeback) no autorizado o de mala fe tras consumir créditos API constituye un incumplimiento grave y conlleva la suspensión inmediata de la cuenta, revocación de claves, recuperación de créditos y envío de registros de uso y recibos a las redes de pago.',
          itemAccountability: 'Asumes plena responsabilidad legal y financiera por todas las solicitudes API, contenidos, aplicaciones derivadas y costes generados mediante tu cuenta y tus claves API.',
          itemIndemnification: 'Aceptas defender, indemnizar y mantener indemne a la plataforma, sus operadores y afiliados frente a cualquier reclamación de terceros, sanción regulatoria, penalización de proveedores subyacentes, daño y honorario legal razonable derivado de tu incumplimiento, uso ilícito o infracción.'
        },
        ipChanges: {
          title: '7. Propiedad intelectual, modificaciones y resolución de disputas',
          body: 'Los derechos de propiedad, actualizaciones de los términos y resolución de disputas en {siteName} se rigen por lo siguiente:',
          itemOwnership: 'Conservas todos los derechos sobre tus prompts de entrada y resultados generados en la medida permitida por la ley y los términos del proveedor subyacente; el software, la interfaz, las marcas y la documentación de la plataforma son propiedad exclusiva de esta y sus licenciantes.',
          itemModifications: 'Notificaremos con antelación los cambios sustanciales mediante aviso en el sitio, correo electrónico o actualización de la fecha de vigencia; el uso continuado tras la entrada en vigor implica su aceptación.',
          itemDisputes: 'Las partes procurarán primero resolver cualquier controversia de buena fe mediante los canales oficiales de soporte antes de acudir a las vías formales conforme a la legislación aplicable en la jurisdicción del operador.'
        }
      },
      contactNoteTitle: '¿Dudas sobre términos o facturación?',
      contactNoteEmpty: 'La información pública de contacto del operador aún no está configurada.',
      corePoliciesTitle: 'Políticas de privacidad y reembolsos',
      privacyCardHint: 'Retención cero de datos para prompts y respuestas',
      refundCardHint: 'Elegibilidad y flujo de autoservicio para créditos no utilizados',
      backToQuickstart: 'Guía de inicio rápido',
      goToSupport: 'Soporte',
      goToLogin: 'Iniciar sesión'
    },
    privacy: {
      documentTitle: 'Política de privacidad y retención cero de datos',
      eyebrow: 'Privacidad y manejo de datos',
      title: 'Política de privacidad y retención cero de datos',
      subtitle: 'Cómo {siteName} gestiona el tráfico API, los metadatos de facturación y la información de la cuenta con estricta retención cero de datos para las cargas de inferencia.',
      zdrHighlightTitle: 'Retención cero de datos para prompts y respuestas de la API',
      zdrHighlightBody: '{siteName} no almacena tus prompts de API, instrucciones del sistema ni respuestas de los modelos en registros persistentes, y nunca utiliza datos de clientes para entrenar modelos de IA.',
      sections: {
        noStorage: {
          title: '1. Qué no almacenamos ni usamos para entrenamiento',
          body: '{siteName} opera como una pasarela API de paso centrada en la privacidad del desarrollador:',
          itemPrompts: 'Los prompts, mensajes de chat, llamadas a herramientas y respuestas generadas se transmiten en memoria y se descartan inmediatamente tras su entrega.',
          itemTraining: 'Las cargas de inferencia de clientes nunca se conservan para entrenar, ajustar ni crear conjuntos de datos de modelos.',
          itemTransit: 'Todo el tráfico API entre tu aplicación, nuestra pasarela y los proveedores de modelos se cifra en tránsito mediante TLS.'
        },
        metadataLogged: {
          title: '2. Metadatos operativos y de facturación que registramos',
          body: 'Para ofrecer contabilidad precisa, control de límites y soporte técnico, registramos únicamente metadatos mínimos sin contenido:',
          itemUsage: 'Marca de tiempo, ID del modelo, referencia de clave API, conteo de tokens (entrada/salida/caché) y coste facturado en USD.',
          itemDiagnostics: 'Código de estado HTTP, latencia e ID de solicitud rastreable (X-Client-Request-ID / X-Request-ID) para investigaciones de soporte.',
          itemSecurity: 'Telemetría transitoria de IP y prevención de abuso necesaria para proteger la disponibilidad y aplicar ACL configuradas.'
        },
        accountBilling: {
          title: '3. Información de cuenta, facturación y pagos',
          body: 'Al crear una cuenta o recargar saldo en {siteName}, almacenamos únicamente la información necesaria para operar tu espacio de trabajo:',
          itemProfile: 'Correo de la cuenta, vínculos de autenticación, perfil de facturación opcional (nombre o empresa, dirección, país, NIF/VAT) usado solo para recibos de pago y registros de pedidos.',
          itemProcessors: 'Los números de tarjeta y credenciales de pago son procesados directamente por proveedores certificados PCI (como Stripe o Airwallex) y nunca se almacenan en nuestros servidores.'
        },
        upstreamSecurity: {
          title: '4. Proveedores de IA y controles de seguridad',
          body: 'Las solicitudes enrutadas a través de {siteName} se envían a endpoints comerciales de API de IA. Puedes proteger tu espacio de trabajo con claves API limitadas, topes de gasto, autenticación en dos pasos (TOTP) y Passkeys.'
        },
        cookies: {
          title: '5. Solo cookies esenciales',
          body: '{siteName} utiliza únicamente cookies y almacenamiento local estrictamente necesarios para sesiones, seguridad, tema e idioma. No utilizamos rastreadores publicitarios de terceros.'
        },
        dataRights: {
          title: '6. Tus controles y derechos GDPR de autoservicio',
          body: 'Puedes actualizar o borrar tu perfil de facturación en Perfil, revocar claves API al instante o contactar con {siteName} para consultas de privacidad.',
          gdprSelfService: 'Conforme al GDPR y las leyes aplicables, puedes exportar una copia JSON de tus datos de cuenta o eliminar tu cuenta permanentemente desde Perfil.',
          managePrivacyCta: 'Abrir controles de privacidad en Perfil'
        }
      },
      contactTitle: 'Consultas de privacidad y protección de datos',
      discordSupport: 'Soporte en Discord'
    },
    refundPolicy: {
      documentTitle: 'Política de reembolsos',
      eyebrow: 'Facturación y reembolsos',
      title: 'Política de reembolsos',
      subtitle: 'Reglas claras y transparentes sobre reembolsos de créditos no utilizados, solicitudes de autoservicio y plazos en {siteName}.',
      summaryTitle: 'Reembolsos justos para créditos prepagos no utilizados',
      summaryBody: 'Los créditos de saldo prepago no utilizados en {siteName} pueden reembolsarse al método de pago original en canales compatibles, con cotizaciones instantáneas desde tu página de Pedidos.',
      sections: {
        eligibility: {
          title: '1. Escenarios elegibles para reembolso',
          body: 'Puedes solicitar un reembolso en los siguientes casos:',
          itemUnused: 'Créditos prepagos no utilizados de pedidos de recarga completados mediante métodos elegibles (como Stripe).',
          itemDuplicate: 'Cobros duplicados accidentales o discrepancias de facturación verificadas.',
          itemPartial: 'Se admiten reembolsos parciales cuando solo se ha consumido parte de una recarga; la cotización refleja automáticamente tu saldo no utilizado.'
        },
        exclusions: {
          title: '2. Elementos no reembolsables',
          itemConsumed: 'Créditos API ya consumidos en solicitudes de modelos y uso de tokens.',
          itemBonus: 'Créditos promocionales, bonos de recarga, reembolsos de referidos y códigos canjeados.',
          itemAbuse: 'Saldos de cuentas suspendidas por fraude, abuso de contracargos o incumplimiento de los Términos.'
        },
        selfService: {
          title: '3. Flujo de reembolso de autoservicio',
          body: 'Los pedidos de saldo elegibles pueden reembolsarse directamente desde la consola:',
          step1: 'Inicia sesión y abre Mis pedidos en tu panel.',
          step2: 'Haz clic en Solicitar reembolso en un pedido completado elegible para revisar la cotización instantánea.',
          step3: 'Indica un breve motivo y confirma. El saldo no utilizado se descontará y el reembolso se enviará al método de pago original.'
        },
        processing: {
          title: '4. Plazos de procesamiento y métodos de pago',
          body: 'Los reembolsos con tarjeta aprobados (como Stripe) se inician de inmediato y suelen reflejarse en 5 a 10 días hábiles según tu banco. Los pagos con criptomonedas (USDT) o manuales pueden requerir verificación de soporte.'
        },
        disputes: {
          title: '5. Consultas y disputas de facturación',
          body: 'Si detectas un cargo inesperado o necesitas ayuda con un pedido en {siteName}, contacta primero con soporte o abre un ticket antes de iniciar un contracargo bancario.'
        }
      },
      openOrdersCta: 'Ir a Mis pedidos',
      contactTitle: 'Soporte de facturación y reembolsos'
    },
    tokushoho: {
      documentTitle: 'Divulgación de la Ley de Transacciones Comerciales (Japón)',
      eyebrow: 'Aviso legal (Japón)',
      title: '特定商取引法に基づく表記',
      subtitle: 'Divulgación comercial legal para clientes en Japón que utilizan {siteName}.',
      fields: {
        seller: 'Operador comercial',
        serviceName: 'Nombre del servicio',
        address: 'Dirección comercial',
        contact: 'Contacto / Soporte',
        price: 'Tarifas del servicio',
        priceValue: 'Mostradas por modelo y plan en USD en la Plaza de modelos y la página de recarga',
        additionalFees: 'Cargos adicionales',
        additionalFeesValue: 'Los costes de conexión a Internet corren por cuenta del cliente; las comisiones de pago, si las hubiera, se muestran antes de pagar.',
        paymentMethods: 'Métodos de pago',
        paymentMethodsValue: 'Tarjetas de crédito/débito (Stripe, incluyendo Apple Pay / Google Pay / JCB cuando estén habilitados) y otros métodos mostrados en el pago.',
        paymentTiming: 'Momento del pago',
        paymentTimingValue: 'Prepago al recargar saldo o adquirir suscripción; la recarga automática cobra al bajar del umbral configurado.',
        deliveryTiming: 'Entrega del servicio',
        deliveryTimingValue: 'Los créditos API y suscripciones se activan de inmediato tras confirmar el pago.',
        returns: 'Cancelaciones y reembolsos',
        returnsValue: 'Los créditos prepagos no utilizados pueden reembolsarse según nuestra Política de reembolsos.',
        disclosedUponRequest: 'Se proporciona sin demora previa solicitud por correo de soporte.',
        contactViaSupport: 'Contáctanos a través de la página de Soporte.'
      }
    },
    partners: {
      documentTitle: "Programa de Socios y Distribuidores",
      eyebrow: "Programa de Socios y Resellers",
      title: "Haz crecer tu negocio de API de IA con {siteName}",
      subtitle: "Colaboramos con distribuidores de API, plataformas relay, comunidades técnicas, estudios de SaaS de IA e integradores. Ofrece acceso multimodelo nativo con precios transparentes, monitoreo en vivo, Cero Retención de Datos (ZDR) y soporte técnico directo.",
      applyTicketCta: "Solicitar por ticket de soporte",
      applyEmailCta: "Escribir a {email}",
      ticketSubject: "Solicitud de cooperación de socio / distribuidor",
      quickOverviewTitle: "Puntos clave del programa",
      highlights: {
        protocols: "Endpoints nativos compatibles con OpenAI, Anthropic y Gemini",
        stability: "Monitoreo de canales en vivo y conmutación ante fallos multi-proveedor",
        privacy: "Cero Retención de Datos (ZDR) para prompts y respuestas",
        support: "Incorporación 1 a 1 y soporte directo por tickets de ingeniería"
      },
      tracksTitle: "Perfiles de socios",
      tracksSubtitle: "Adaptamos la incorporación a tu modelo de negocio, ya sea distribución API, comunidad de desarrolladores o integración para clientes.",
      tracks: {
        resellers: {
          title: "Distribuidores y canales relay API",
          description: "Conecta un suministro multimodelo estable a tu plataforma de distribución con enrutamiento predecible y medición transparente."
        },
        creators: {
          title: "Comunidades, KOLs y educadores",
          description: "Recomienda una pasarela API rápida y confiable a comunidades de código, blogs técnicos y cursos con seguimiento transparente."
        },
        studios: {
          title: "Estudios de apps de IA y SaaS",
          description: "Impulsa proyectos de clientes y productos SaaS multi-inquilino con una sola pasarela y claves API aisladas."
        },
        integrators: {
          title: "Integradores y agencias",
          description: "Integra modelos de lenguaje, código, imagen y herramientas en flujos sectoriales con soporte técnico ágil."
        }
      },
      advantagesTitle: "Por qué asociarte con {siteName}",
      advantagesSubtitle: "Diseñado para tráfico en producción, operación transparente y retención duradera.",
      advantages: {
        unifiedApi: {
          title: "Compatibilidad multimodelo unificada",
          description: "Accede a Claude, GPT, DeepSeek, Gemini, GLM, Kimi y MiniMax mediante protocolos nativos OpenAI y Anthropic, compatible con Claude Code, Cursor, Cline, OpenCode y Codex CLI."
        },
        pricing: {
          title: "Precios competitivos y transparentes",
          description: "Tarifas públicas por grupo de modelos y facturación en tiempo real sin recargos ocultos de plataforma."
        },
        monitoring: {
          title: "Visibilidad en vivo de canales",
          description: "Telemetría de estado en tiempo real y conmutación automática para reducir incidencias y latencia imprevista."
        },
        privacy: {
          title: "Cero Retención de Datos por defecto",
          description: "Arquitectura passthrough que nunca almacena ni entrena con prompts o respuestas de tus usuarios."
        },
        management: {
          title: "Claves aisladas y telemetría clara",
          description: "Emite claves independientes por proyecto o cliente y consulta consumos y saldos en tiempo real."
        },
        engineeringSupport: {
          title: "Escalamiento técnico con Request ID",
          description: "Tickets directos con diagnóstico por Request ID para acelerar integraciones y resolver incidencias rápidamente."
        }
      },
      benefitsTitle: "Beneficios para socios",
      benefitsSubtitle: "Alineamos el esquema comercial 1 a 1 según tu canal y necesidades operativas.",
      benefits: {
        tailoredPlan: {
          title: "Condiciones de cooperación a medida",
          description: "Esquemas flexibles para distribución, suministro mayorista o referidos que evolucionan junto con tu volumen."
        },
        priorityRouting: {
          title: "Acompañamiento técnico y enrutamiento",
          description: "Asesoría en selección de grupos de modelos, protocolos, caché de prompts y planificación de concurrencia."
        },
        transparentBilling: {
          title: "Control y conciliación en autoservicio",
          description: "Logs detallados de solicitudes y movimientos de saldo para mantener tu operación auditable."
        },
        enablement: {
          title: "Documentación lista para compartir",
          description: "Reutiliza guías de inicio rápido, ejemplos de SDK y directorio público de modelos para acelerar la adopción."
        }
      },
      processTitle: "Proceso de incorporación",
      processSubtitle: "Cuatro pasos simples desde la solicitud inicial hasta producción.",
      process: {
        step1: {
          title: "Envía tu solicitud",
          description: "Abre un ticket con asunto prellenado o escribe a nuestro correo comercial resumiendo tu perfil y caso de uso."
        },
        step2: {
          title: "Alineación 1 a 1",
          description: "Revisamos tus modelos objetivo, protocolos y flujo de distribución para definir el plan adecuado."
        },
        step3: {
          title: "Integración y pruebas",
          description: "Configuramos claves y accesos de prueba para validar streaming, caché y llamadas de herramientas."
        },
        step4: {
          title: "Lanzamiento y soporte continuo",
          description: "Pasa a producción con monitoreo continuo, soporte por tickets y margen para escalar."
        }
      },
      contactTitle: "¿Listo para convertirte en socio?",
      contactSubtitle: "Contáctanos mediante ticket en línea (más rápido) o correo comercial. El equipo de {siteName} te responderá directamente.",
      ticketCardTitle: "Ticket de soporte en línea",
      ticketCardDescription: "Prellena automáticamente el asunto de solicitud de socio para hacer seguimiento desde tu consola.",
      emailCardTitle: "Correo comercial",
      emailCardDescription: "¿Prefieres correo? Envía tu propuesta directamente a nuestro equipo.",
      checklistTitle: "Qué incluir en tu solicitud",
      checklistHint: "Incluir estos cuatro datos nos ayuda a proponerte el plan adecuado desde la primera respuesta:",
      copyTemplateCta: "Copiar plantilla",
      checklist: {
        role: "Tipo de socio (reseller, canal relay, comunidad/KOL, estudio SaaS o integrador)",
        models: "Modelos y protocolos principales (Claude, GPT, DeepSeek, Gemini, SDK OpenAI/Anthropic)",
        scenario: "Escenario de uso y audiencia (herramientas de código, distribución API, SaaS, comunidad, etc.)",
        contact: "Canal de contacto preferido y zona horaria (correo, cuenta de consola u otro medio)"
      },
      faqTitle: "Preguntas frecuentes",
      faq: {
        who: {
          question: "¿Quién puede postularse al programa de socios?",
          answer: "Distribuidores de API, plataformas relay, comunidades de desarrolladores, creadores técnicos, estudios SaaS e integradores con casos de uso comerciales o técnicos legítimos."
        },
        protocols: {
          question: "¿Qué protocolos y herramientas son compatibles?",
          answer: "Compatibilidad con API OpenAI estándar, Anthropic Messages nativo y Gemini, funcionando con Claude Code, Cursor, Cline, Roo Code, OpenCode, Codex CLI y SDKs personalizados."
        },
        terms: {
          question: "¿Cómo se confirman las condiciones y la liquidación?",
          answer: "Cada canal opera de forma distinta, por lo que confirmamos las condiciones comerciales, accesos y liquidación 1 a 1 tras revisar tu solicitud."
        },
        privacy: {
          question: "¿Cómo se protegen la privacidad y estabilidad de los clientes finales?",
          answer: "Aplicamos Cero Retención de Datos (ZDR) sin almacenamiento para entrenamiento, junto con monitoreo de canales en vivo y diagnóstico por Request ID."
        }
      }
    }
  },
  blog: {
    title: 'Blog',
    description: 'Novedades del producto, notas de ingeniería de IA, comparativas y guías prácticas de integración.',
    readMore: 'Leer artículo',
    publishedAt: 'Publicado el {date}',
    backToList: 'Volver al blog',
    onThisPage: 'En esta página',
    emptyTitle: 'Aún no hay artículos publicados',
    emptyDescription: 'Las publicaciones aparecerán aquí en cuanto estén disponibles.',
    emptyPageTitle: 'No hay artículos en esta página',
    backToFirstPage: 'Ir a la primera página',
    notFoundTitle: 'Artículo no encontrado',
    notFoundDescription: 'Es posible que esta publicación haya sido retirada, movida o eliminada.',
    unavailableTitle: 'Blog no disponible',
    unavailableDescription: 'El modo actual del sitio restringe el acceso público a los artículos del blog.',
    loadFailedTitle: 'No se pudo cargar el blog',
    loadFailedDescription: 'Comprueba tu conexión e inténtalo de nuevo.',
    retry: 'Reintentar',
    prevPage: 'Anterior',
    nextPage: 'Siguiente',
    pageOf: 'Página {page} de {total}',
    totalPosts: '{count} artículo | {count} artículos',
    translation: {
      title: 'Traducciones del artículo',
      hint: 'Bilibili Index-Translate traduce el título, el resumen y el texto Markdown en segundo plano y genera un enlace por idioma. Las traducciones se publican cuando se publica el original.',
      source: 'Idioma original',
      queue: 'Traducir selección',
      selectAll: 'Seleccionar todo',
      selectNone: 'Quitar selección',
      missing: 'Sin traducir',
      queued: 'En cola',
      running: 'Traduciendo',
      ready: 'Pendiente de publicación',
      live: 'Publicado',
      stale: 'Original actualizado',
      failed: 'Error de traducción',
      retrying: 'Reintento pendiente',
      open: 'Ver traducción',
      statusFailed: 'No se pudo cargar el estado de la traducción.',
      queuedToast: 'Solicitud enviada. Puedes cerrar el editor.',
    },
    editorial: {
      mastheadLabel: 'El blog',
      mastheadHeadline: 'Notas y lanzamientos.',
      latestLabel: 'Último',
      subscribeRss: 'Suscribirse con RSS',
      rssFeed: 'Canal RSS',
      coverStory: 'Historia principal',
      readStory: 'Leer la historia',
      moreStories: 'Más artículos',
      publishedLabel: 'Publicado',
      readingLabel: 'Lectura',
      readingMinutes: '{minutes} min',
      copyLink: 'Copiar enlace',
      copiedLink: 'Copiado',
      allPosts: 'Todos los artículos',
      keepReading: 'Seguir leyendo',
      backPagesDocsLabel: 'Documentación',
      backPagesDocsTitle: 'Guías, referencia de la API y notas de configuración para trabajar con {siteName}.',
      backPagesDocsAction: 'Ver documentación',
      backPagesSupportLabel: 'Soporte',
      backPagesSupportTitle: 'Preguntas, estado del servicio y ayuda directa para equipos que usan {siteName}.',
      backPagesSupportAction: 'Ir a soporte',
      backPagesSubscribeLabel: 'Suscribirse',
      backPagesSubscribeBody: 'Nuevos artículos en tu lector en cuanto se publican. Sin cuenta ni lista de correo.',
      backPagesQuickstartPrompt: '¿Empiezas con {siteName}?',
      backPagesQuickstartAction: 'Ver inicio rápido'
    }
  },
  profile: {
    balanceNotify: {
      webhookUrl: 'URL de alerta Webhook (Discord / Slack / JSON personalizado)',
      webhookUrlHint: 'Endpoint HTTPS público opcional que recibe alertas JSON compatibles con Discord/Slack cuando tu saldo baja del umbral. Déjalo vacío para desactivarlo.',
      webhookUrlPlaceholder: 'https://discord.com/api/webhooks/... o https://hooks.slack.com/services/...',
      webhookUrlInvalid: 'Introduce una URL de webhook http:// o https:// válida.',
      webhookUrlTooLong: 'La URL del webhook no puede superar los 500 caracteres.',
      webhookSaved: 'URL de alerta Webhook guardada',
      webhookCleared: 'URL de alerta Webhook eliminada',
      webhookTestButton: 'Enviar alerta de prueba',
      webhookTesting: 'Enviando...',
      webhookTestSuccess: 'Alerta Webhook de prueba enviada correctamente',
      webhookTestFailed: 'No se pudo enviar la alerta Webhook de prueba'
    },
    gdpr: {
      title: 'Privacidad y control de datos (GDPR)',
      description: 'Descarga una copia JSON portable de los datos de tu cuenta o elimina tu cuenta permanentemente.',
      exportTitle: 'Exportar mis datos de cuenta',
      exportDescription: 'Descarga un archivo JSON con tu perfil, datos de facturación, identidades vinculadas, metadatos enmascarados de claves API, pedidos y equipos (sin contraseñas ni secretos).',
      exportButton: 'Exportar mis datos (JSON)',
      exporting: 'Exportando...',
      exportSuccess: 'Datos de cuenta descargados',
      deleteTitle: 'Eliminar cuenta',
      deleteDescription: 'Desactiva permanentemente tu cuenta, revoca todas tus claves API y desvincula los métodos de pago guardados. Esta acción no se puede deshacer.',
      deleteButton: 'Eliminar cuenta',
      deleteModalTitle: 'Eliminar tu cuenta permanentemente',
      deleteWarning: 'Se revocarán de inmediato todas tus claves API, se desvinculará tu tarjeta de recarga automática y tu cuenta quedará desactivada permanentemente.',
      confirmEmailLabel: 'Escribe el correo de tu cuenta para confirmar',
      confirmEmailPlaceholder: 'Introduce tu dirección de correo exacta',
      passwordLabel: 'Contraseña actual (opcional para cuentas solo OAuth)',
      passwordPlaceholder: 'Introduce tu contraseña actual',
      confirmDeleteButton: 'Confirmar eliminación de cuenta',
      deleting: 'Eliminando...',
      deleteSuccess: 'Tu cuenta ha sido eliminada',
      adminForbidden: 'Las cuentas de administrador no pueden autoeliminarse.',
      teamOwnershipActive: 'Elimina o transfiere equipos con otros miembros activos antes de borrar tu cuenta.',
      emailMismatch: 'El correo introducido no coincide con el de tu cuenta.'
    },
    trialCredit: {
      claimableTitle: 'Crédito de prueba gratuito disponible',
      claimableDescription: 'Vincula {providers} abajo para reclamar automáticamente hasta ${amount} USD en crédito de prueba.',
      claimedBadge: 'Crédito de prueba reclamado',
      claimedDescription: 'Has reclamado ${amount} USD en créditos de prueba en esta cuenta.',
      allowedGroupsHint: 'El crédito de prueba solo se puede usar en los grupos designados: {groups}.'
    }
  },
  teams: {
    title: 'Espacios de equipo',
    subtitle: 'Comparte un único saldo USD en tu equipo con límites de gasto por miembro y seguimiento de uso.',
    createTeam: 'Crear equipo',
    createModalTitle: 'Crear espacio de equipo',
    createSuccess: 'Espacio de equipo creado',
    teamName: 'Nombre del equipo',
    teamNamePlaceholder: 'p. ej., Acme AI Engineering',
    monthlyBudget: 'Presupuesto mensual del equipo (USD)',
    monthlyBudgetHint: 'Objetivo mensual opcional en USD (0 = ilimitado).',
    unlimited: 'Ilimitado',
    sharedBalance: 'Saldo compartido',
    membersCount: '{count} miembros',
    empty: {
      title: 'Colabora con un saldo USD compartido',
      description: 'Crea un espacio de equipo ligero para que tus compañeros emitan claves API financiadas desde un solo saldo, con topes individuales y análisis de ahorro.',
      featurePool: 'Un saldo USD compartido facturado desde la cuenta del propietario',
      featureCaps: 'Límites de gasto USD por miembro aplicados automáticamente en cada clave',
      featureUsage: 'Solicitudes, tokens, coste facturado y ahorro frente al precio oficial por miembro',
      cta: 'Crear tu primer equipo'
    },
    roles: {
      owner: 'Propietario',
      admin: 'Admin',
      member: 'Miembro'
    },
    tabs: {
      members: 'Miembros e invitaciones',
      keys: 'Claves API del equipo',
      usage: 'Uso y ahorro'
    },
    settings: {
      button: 'Ajustes del equipo',
      title: 'Ajustes del equipo',
      saveSuccess: 'Ajustes del equipo actualizados',
      dangerTitle: 'Zona de peligro',
      dangerDesc: 'Eliminar este equipo revoca permanentemente todas sus claves API y invitaciones pendientes. Los registros de uso se conservan.',
      deleteButton: 'Eliminar equipo',
      deleteConfirm: '¿Seguro que deseas eliminar "{name}"? Todas las claves API del equipo serán revocadas.',
      deleteSuccess: 'Equipo eliminado'
    },
    members: {
      title: 'Miembros del equipo',
      member: 'Miembro',
      role: 'Rol',
      budgetLimit: 'Tope de gasto (USD)',
      joinedAt: 'Se unió',
      actions: 'Acciones',
      editBudget: 'Editar miembro',
      updateSuccess: 'Miembro actualizado',
      remove: 'Eliminar',
      removeConfirm: '¿Eliminar a {name} de este equipo? Sus claves API del equipo serán revocadas.',
      removeSuccess: 'Miembro eliminado del equipo',
      leave: 'Salir del equipo',
      leaveConfirm: '¿Salir de "{name}"? Tus claves API de este equipo serán revocadas.',
      leaveSuccess: 'Has salido del equipo',
      you: 'Tú'
    },
    invites: {
      title: 'Invitar miembro',
      email: 'Correo del compañero',
      emailPlaceholder: "teammate{'@'}company.com",
      role: 'Rol',
      budgetLimit: 'Tope del miembro (USD)',
      budgetLimitHint: '0 = ilimitado dentro del saldo del equipo',
      send: 'Crear enlace de invitación',
      createdSuccess: 'Invitación creada: copia y comparte el enlace',
      pendingTitle: 'Invitaciones pendientes',
      empty: 'No hay invitaciones pendientes.',
      expiresAt: 'Expira: {date}',
      copyLink: 'Copiar enlace',
      linkCopied: 'Enlace de invitación copiado',
      revoke: 'Revocar',
      revokedSuccess: 'Invitación revocada'
    },
    keys: {
      title: 'Claves API del equipo',
      description: 'Las claves del equipo usan el saldo compartido del propietario respetando el límite USD de cada miembro.',
      create: 'Crear clave del equipo',
      createModalTitle: 'Crear clave API del equipo',
      name: 'Nombre de la clave',
      namePlaceholder: 'p. ej., Claude Code - Frontend',
      group: 'Grupo de modelos',
      groupPlaceholder: 'Selecciona un grupo (opcional)',
      member: 'Asignar a miembro',
      quota: 'Tope de la clave (USD)',
      quotaHint: '0 = ilimitado (o hasta el límite del miembro asignado).',
      quotaExceedsMemberCap: 'El tope de la clave no puede superar el límite del miembro (${limit}).',
      keyColumn: 'Clave API',
      ownerColumn: 'Miembro',
      spendColumn: 'Gastado / Tope',
      statusColumn: 'Estado',
      empty: 'Aún no hay claves API del equipo.',
      copyKey: 'Copiar clave',
      copied: 'Copiada',
      revoke: 'Revocar',
      revokeConfirm: '¿Revocar la clave "{name}"? Las solicitudes con esta clave fallarán de inmediato.',
      createdSuccess: 'Clave API del equipo creada',
      revokedSuccess: 'Clave API del equipo revocada'
    },
    usage: {
      title: 'Uso y ahorro por miembro',
      description: 'Consulta gasto API, tokens consumidos y ahorro frente al precio oficial por miembro.',
      member: 'Miembro',
      requests: 'Solicitudes',
      tokens: 'Tokens',
      billedCost: 'Coste facturado',
      savedCost: 'Ahorro vs oficial',
      budgetUsage: 'Uso del presupuesto',
      empty: 'Aún no hay uso registrado para este equipo.',
      totalBilled: 'Total facturado',
      totalSaved: 'Ahorro total',
      totalRequests: 'Solicitudes totales'
    },
    invitePage: {
      title: 'Invitación al equipo',
      subtitle: 'Revisa los detalles del espacio para aceptar tu invitación y unirte al equipo.',
      invitedTo: 'Invitado al espacio',
      roleLabel: 'Rol asignado',
      budgetLabel: 'Tu límite de gasto',
      inviterLabel: 'Invitado por',
      invitedEmailLabel: 'Correo invitado',
      expiresLabel: 'Expira',
      acceptButton: 'Aceptar y unirme',
      accepting: 'Uniéndote...',
      acceptSuccess: '¡Bienvenido a {name}!',
      goToTeams: 'Ir a Equipos',
      invalidTitle: 'Invitación no disponible',
      wrongEmailHint: 'Asegúrate de iniciar sesión con el correo exacto al que se envió la invitación.',
      statusExpired: 'Esta invitación ha expirado.',
      statusRevoked: 'Esta invitación ha sido revocada.',
      statusAccepted: 'Esta invitación ya fue aceptada.'
    }
  },
  admin: {
    accounts: {
      deepSeekTemperatureCompat: 'Compatibilidad de temperature para DeepSeek (proxy Bailian)',
      deepSeekTemperatureCompatHint: 'Actívalo solo para proxies que reenvían a Bailian. En solicitudes de DeepSeek, los valores menores que 0 pasan a 0 y los valores de 2 o más pasan a 1.99. Déjalo desactivado para reenviar temperature sin cambios.'
    },
    groups: {
      translationSettings: {
        title: 'Configuración del motor de traducción',
        description: 'Elige el proveedor de traducción (Bilibili Index-Translate o API compatible con OpenAI) compartido entre Grupos, Blog y Documentación.'
      },
      batchTranslate: {
        button: 'Traducción masiva',
        title: 'Traducción automática masiva de grupos',
        description: 'Rellena automáticamente las traducciones faltantes de nombres y descripciones de grupos usando el proveedor configurado.',
        targetLocales: 'Idiomas de destino',
        selectAll: 'Seleccionar todo',
        clearSelection: 'Limpiar',
        overwriteLabel: 'Sobrescribir traducciones existentes',
        overwriteHint: 'Desactivado por defecto para conservar las traducciones existentes y rellenar solo las faltantes.',
        start: 'Iniciar traducción masiva',
        running: 'Traduciendo...',
        progressCurrent: 'Traduciendo "{name}" ({current}/{total})...',
        summaryTitle: 'Resumen de traducción masiva',
        summaryTotal: '{total} grupo(s) procesado(s)',
        statTranslated: 'Traducidos',
        statSkipped: 'Omitidos',
        statFailed: 'Fallidos',
        errorsTitle: 'Grupos con error',
        completedSuccess: 'Traducción masiva completada: {translated} traducidos, {skipped} omitidos.',
        completedWithErrors: 'Traducción masiva completada con errores: {translated} traducidos, {skipped} omitidos, {failed} fallidos.',
        failed: 'Error en la traducción masiva. Verifica la configuración del proveedor e inténtalo de nuevo.'
      },
      limitHours: '{hours} h',
      subscription: {
        windowHours: 'Ventana móvil de ráfaga (horas)',
        windowHoursHint: 'Establece 0 para desactivar. Ejemplo: 5 h aplica un límite móvil de ráfaga de 5 horas (0–168 horas).',
        windowOff: 'Desactivado',
        windowHoursOption: '{hours} h',
        windowHoursInvalid: 'Las horas de la ventana móvil deben ser un número entero entre 0 y 168',
        windowLimit: 'Límite de ventana móvil (USD)',
        windowLimitHint: 'Gasto máximo permitido en cada ventana móvil de {hours} horas. Déjalo vacío para sin límite.',
        allowBalanceOverflow: 'Permitir uso adicional (desbordamiento de saldo)',
        allowBalanceOverflowHint: 'Cuando se alcanza un límite de cuota de suscripción, los usuarios que activen Uso adicional facturarán automáticamente a su saldo prepago en lugar de recibir errores HTTP 429.',
        extraUsageBadge: 'Uso adicional'
      },
      explicitPricing: {
        deepseekToolsTitle: 'Precios de herramientas DeepSeek',
        deepseekToolsHint: 'Cubre los endpoints Search, Fetch, OCR, TTS y ASR. Déjalo vacío para usar los precios base oficiales; 0 significa gratis. Si Fetch está vacío hereda el precio base de Search. Aplica el multiplicador efectivo del grupo o usuario por defecto (sin tarifa pico), o activa un multiplicador independiente para herramientas.',
        deepseekToolsEnableHint: "Selecciona qué endpoints de herramientas independientes de DeepSeek están habilitados en este grupo. Las herramientas deshabilitadas se ocultan en el Catálogo de Modelos y se bloquean en /v1/tools/*.",
        deepseekToolsSelectAll: "Seleccionar todo",
        deepseekToolsDisableAll: "Deshabilitar todo",
        deepseekToolsAllDisabledNotice: "Todas las herramientas independientes de DeepSeek están deshabilitadas para este grupo. No aparecerán en el Catálogo de Modelos y las solicitudes a /v1/tools/* devolverán 403.",
        deepseekToolPreviewDisabled: "Deshabilitado",
        toolRateIndependent: 'Usar multiplicador independiente de herramientas',
        toolRateMultiplier: 'Multiplicador independiente de herramientas',
        deepseekSearchPricePer1k: 'Precio base de Search por 1.000 llamadas',
        deepseekSearchPricePlaceholder: 'Predeterminado 5',
        deepseekFetchPricePer1k: 'Precio base de Fetch por 1.000 llamadas',
        deepseekFetchPricePlaceholder: 'Hereda Search (o 5)',
        ocrPricePer1kPages: 'Precio base de OCR por 1.000 páginas',
        ocrPricePlaceholder: 'Predeterminado 1.5',
        deepseekTtsPerMillionChars: 'Precio base de TTS por 1M caracteres',
        deepseekTtsPlaceholder: 'Predeterminado 300 (3 por 10.000 caracteres)',
        deepseekAsrPerHour: 'Precio base de ASR por hora',
        deepseekAsrPlaceholder: 'Predeterminado 0.78',
        deepseekToolPreviewTitle: 'Vista previa del precio unitario efectivo ({multiplier}x)',
        deepseekToolPreviewFree: 'Gratis',
        deepseekToolPreviewInherited: 'Hereda Search',
        deepseekToolPreviewDefault: 'Predeterminado',
        invalidDeepseekToolPrice: 'Los precios de herramientas DeepSeek y el multiplicador independiente deben ser números no negativos. Deja los precios vacíos para usar los valores base.',
        searchProviderBaseUrl: 'URL base dedicada para Search/Fetch',
        searchProviderBaseUrlPlaceholder: 'Vacío usa la URL base de la cuenta del modelo',
        searchProviderApiKey: 'Clave API dedicada para Search/Fetch',
        searchProviderApiKeyPlaceholder: 'Vacío la mantiene sin cambios; nunca se vuelve a mostrar',
        searchProviderApiKeyConfigured: 'Hay una clave configurada. Déjala vacía para conservarla.',
        searchProviderApiKeyClear: 'Borrar la clave de búsqueda guardada'
      }
    },
    subscriptions: {
      window: 'Ventana móvil',
      windowHoursLabel: '{hours}h',
      resetQuotaSelectWindows: "Selecciona las ventanas de cuota a restablecer para '{user}':",
      resetRollingWindow: 'Restablecer ventana móvil',
      resetRollingWindowHours: 'Restablecer ventana móvil ({hours} h)',
      resetQuotaSelectAtLeastOne: 'Selecciona al menos una ventana de cuota para restablecer',
      resetQuotaHint: 'El consumo en las ventanas seleccionadas se pondrá a cero y sus temporizadores se reiniciarán.',
      extraUsageOn: 'Uso adicional: ACTIVO',
      extraUsageOff: 'Uso adicional: INACTIVO',
      autoRenewWaffo: 'Renovación auto.: Waffo',
      autoRenewWaffoPastDue: 'Waffo: Vencido',
      autoRenewWaffoCanceling: 'Waffo: Cancelando',
      autoRenewWaffoCanceled: 'Waffo: Cancelado',
      autoRenewWallet: 'Renovación auto.: Saldo/Tarjeta',
      autoRenewFailed: 'Error de renovación ({count})'
    },
    channels: {
      form: {
        defaultPrices: 'Precios predeterminados (respaldo si ningún tramo coincide)'
      }
    },
    settings: {
      emailProvider: {
        label: 'Proveedor de correo',
        smtp: 'SMTP',
        resend: 'Resend (HTTP API)',
        smtpHint: 'Envía correos mediante un servidor SMTP estándar.',
        resendHint: 'Envía correos mediante la API HTTP de Resend sin abrir puertos SMTP.'
      },
      resend: {
        title: 'Configuración de Resend',
        description: 'Configura la API HTTP de Resend para el envío transaccional de correos',
        apiKey: 'Clave API de Resend',
        apiKeyPlaceholder: 're_xxxxxxxxx',
        apiKeyConfiguredPlaceholder: 'Configurada (déjala en blanco para conservarla)',
        apiKeyHint: 'Crea una clave API en tu panel de Resend:',
        apiKeyConfiguredHint: 'Clave API configurada. Déjala en blanco para conservar el valor actual o gestiónala en',
        apiKeysLink: 'Resend API Keys',
        fromEmail: 'Correo del remitente',
        fromEmailPlaceholder: "noreply{'@'}mail.yourdomain.com",
        fromEmailHint: "Usa una dirección de un dominio verificado (p. ej., noreply{'@'}mail.yourdomain.com) o onboarding{'@'}resend.dev para pruebas en sandbox.",
        fromName: 'Nombre del remitente',
        fromNamePlaceholder: 'Sub2API',
        fromNameHint: 'Nombre visible opcional para los destinatarios.',
        replyTo: 'Correo de respuesta (Reply-To)',
        replyToPlaceholder: "support{'@'}yourdomain.com",
        replyToHint: 'Dirección opcional que recibe las respuestas a los correos del sistema.',
        connectionSuccess: 'Conexión con la API de Resend verificada',
        failedToTest: 'No se pudo verificar la conexión con la API de Resend',
        broadcastSectionTitle: 'Difusiones y aislamiento de subdominio (Opcional)',
        broadcastSectionDescription: "Usa un subdominio dedicado (p. ej., news{'@'}news.yourdomain.com) para difusiones a clientes, de modo que bajas o rebotes nunca afecten los correos transaccionales de verificación o restablecimiento. Déjalo vacío para reutilizar el correo de remitente anterior.",
        openBroadcastsLink: 'Abrir difusiones a clientes',
        broadcastFromEmail: 'Correo de remitente para difusiones',
        broadcastFromEmailPlaceholder: "news{'@'}news.yourdomain.com",
        broadcastFromEmailHint: "Dirección opcional en subdominio dedicado (p. ej., news{'@'}news.yourdomain.com). Si está vacía, usa el correo de remitente anterior.",
        broadcastFromName: 'Nombre de remitente para difusiones',
        broadcastFromNamePlaceholder: 'Novedades de Sub2API',
        broadcastFromNameHint: 'Nombre visible opcional para difusiones. Si está vacío, usa el nombre de remitente o del sitio.',
        broadcastReplyTo: 'Correo de respuesta para difusiones (Reply-To)',
        broadcastReplyToPlaceholder: "hello{'@'}yourdomain.com",
        broadcastReplyToHint: 'Dirección opcional para respuestas a difusiones. Si está vacía, usa el correo Reply-To anterior.'
      },
      testEmail: {
        descriptionResend: 'Envía un correo de prueba con Resend para verificar tu clave API y el remitente'
      },
      payment: {
        providerWaffo: 'Waffo Pancake (MoR)',
        field_taxCategory: 'Categoría fiscal',
        field_environment: 'Entorno',
        field_allowPromotionCodes: 'Permitir códigos promocionales',
        field_webhookPublicKey: 'Clave pública de Webhook',
        field_waffoMerchantIdHint: 'Merchant ID del panel de Waffo (por ejemplo, MER_xxx).',
        field_waffoStoreIdHint: 'Store ID del panel de Waffo (por ejemplo, STO_xxx).',
        field_waffoPrivateKeyHint: 'Clave privada RSA del comercio (PEM o Base64 PKCS#8/PKCS#1) usada para firmar solicitudes a la API de Waffo. Déjala en blanco al editar para conservar la clave guardada.',
        field_waffoProductIdHint: 'Product ID opcional de Waffo (por ejemplo, PROD_xxx). Déjalo vacío para que el backend cree o reutilice automáticamente un producto de precio dinámico.',
        field_waffoTaxCategoryHint: 'Categoría fiscal usada para el cálculo global de impuestos MoR de Waffo (predeterminado: saas).',
        field_waffoEnvironmentHint: 'Selecciona auto para seguir la URL base de la API de Waffo, o fuerza el modo prod / test.',
        field_waffoAllowPromotionCodesHint: 'Indica si los usuarios pueden introducir códigos promocionales de Waffo en el checkout alojado (predeterminado: false).',
        field_waffoWebhookPublicKeyHint: 'Clave pública RSA opcional de Waffo (PEM o Base64) para verificar firmas de webhook. Déjala vacía para usar la clave pública integrada del entorno activo.',
        field_waffoApiBaseHint: 'URL base de la API de Waffo Pancake. Predeterminado: https://api.waffo.ai.',
        waffoWebhookHint: 'Configura la siguiente URL como endpoint de Webhook en el panel de Waffo para acreditar automáticamente los pedidos completados:',
        waffoGuideSummary: 'Acepta pagos globales mediante el checkout alojado de Waffo Pancake con gestión fiscal Merchant of Record (MoR).',
        waffoGuideStep1: 'Introduce tu Merchant ID, Store ID y clave privada RSA del panel de Waffo.',
        waffoGuideStep2: 'Añade la URL de Webhook de abajo en el panel de Waffo (y, opcionalmente, pega una clave pública de Webhook personalizada).',
        waffoGuideStep3: 'Elige el modo ventana emergente o redirección para el checkout alojado; los pedidos se acreditan al recibir el webhook verificado.',
        waffoGuideNote: 'Waffo Pancake actúa como Merchant of Record (MoR). Los reembolsos automáticos por API están deshabilitados; procesa los reembolsos directamente en el panel de Waffo.',
        waffoRefundDisabledNote: 'Los reembolsos MoR de Waffo Pancake deben procesarse en el panel de Waffo; los interruptores de reembolso automático están deshabilitados.',
      }
    },
    emailBroadcasts: {
      title: 'Difusiones por correo',
      description: 'Sincroniza segmentos de clientes y envía lanzamientos de modelos, novedades de producto y avisos con Resend Broadcasts.',
      actions: {
        emailSettings: 'Configuración de correo',
        openResendDashboard: 'Abrir panel de Resend',
        refresh: 'Actualizar',
        newBroadcast: 'Nueva difusión',
      },
      status: {
        fromLabel: 'Remitente de difusión',
        replyToLabel: 'Responder a',
        notConfigured: 'No configurado',
        dedicatedDomainBadge: 'Remitente de difusión dedicado',
        subdomainTipBadge: 'Consejo de subdominio',
        subdomainTipHint: "Usando el mismo remitente que los correos transaccionales. Configura un subdominio dedicado (p. ej., news{'@'}news.yourdomain.com) en Configuración de correo para proteger la entregabilidad.",
        unsubscribedBadge: '{count} dados de baja',
      },
      alerts: {
        notConfiguredTitle: 'Clave API de Resend no configurada',
        notConfiguredDesc: 'Configura tu clave API de Resend y tu dominio verificado en Configuración de correo antes de sincronizar contactos o enviar difusiones.',
        goToSettings: 'Ir a configuración de correo',
        fullAccessTitle: 'Se requiere una clave API Full Access de Resend',
        fullAccessDesc: 'Las difusiones, segmentos y contactos de Resend requieren una clave API Full Access (las claves solo de envío no tienen permiso). Crea una clave Full Access en Resend y actualízala en Configuración de correo.',
        openResendApiKeys: 'Abrir Resend API Keys',
      },
      tabs: {
        broadcasts: 'Difusiones',
        directBatch: 'Envío directo por lotes',
        segmentsSync: 'Segmentos y sincronización',
      },
      table: {
        name: 'Campaña',
        subject: 'Asunto',
        segment: 'Segmento',
        status: 'Estado',
        time: 'Programado / Enviado',
        actions: 'Acciones',
        untitled: 'Difusión sin título',
        sentAt: 'Enviado',
        scheduledAt: 'Programado',
        createdAt: 'Creado',
        emptyTitle: 'Aún no hay difusiones por correo',
        emptyDesc: 'Sincroniza un segmento de clientes y crea tu primera campaña de difusión.',
        viewDetail: 'Ver',
        sendNow: 'Enviar ahora',
        schedule: 'Programar',
        delete: 'Eliminar',
      },
      broadcastStatuses: {
        draft: 'Borrador',
        queued: 'En cola',
        sending: 'Enviando',
        sent: 'Enviado',
        scheduled: 'Programado',
        cancelled: 'Cancelado',
      },
      composer: {
        title: 'Nueva difusión por correo',
        starterTemplates: 'Plantillas rápidas',
        templates: {
          model_launch: 'Lanzamiento de nuevo modelo',
          product_update: 'Actualización de producto',
          promo_offer: 'Oferta especial / Bono de recarga',
        },
        nameLabel: 'Nombre de campaña',
        namePlaceholder: 'p. ej., Lanzamiento de modelos Q2',
        segmentLabel: 'Segmento objetivo',
        segmentPlaceholder: 'Selecciona un segmento de Resend',
        noSegmentsHint: 'Aún no hay segmentos.',
        manageSegmentsLink: 'Crear o sincronizar un segmento',
        subjectLabel: 'Asunto',
        subjectPlaceholder: 'Escribe el asunto del correo',
        previewTextLabel: 'Texto de vista previa',
        previewTextPlaceholder: 'Resumen corto visible en la bandeja de entrada (opcional)',
        senderOverridesToggle: 'Sobrescribir remitente (Opcional)',
        fromEmailLabel: 'Correo de remitente alternativo',
        fromNameLabel: 'Nombre de remitente alternativo',
        replyToLabel: 'Reply-To alternativo',
        htmlContentLabel: 'Contenido HTML',
        htmlPlaceholder: 'Pega o escribe el HTML adaptable del correo...',
        viewSplit: 'Dividido',
        viewHtml: 'HTML',
        viewPreview: 'Vista previa',
        mergeTagsLabel: 'Insertar etiqueta',
        mergeTagFirstNameTitle: 'Insertar nombre del destinatario con texto alternativo',
        mergeTagUnsubscribeTitle: 'Insertar enlace de baja en un clic de Resend',
        previewHeading: 'Vista previa en vivo aislada',
        complianceNote: 'Los encabezados List-Unsubscribe y un pie de página de baja en un clic se garantizan automáticamente en cada difusión.',
        testPreviewLabel: 'Enviar vista previa de prueba',
        testPreviewPlaceholder: "admin{'@'}yourdomain.com",
        sendTestPreview: 'Enviar prueba',
        sendingTest: 'Enviando prueba...',
        scheduleAtLabel: 'Programar fecha y hora de envío',
        saveDraft: 'Guardar borrador',
        scheduleSend: 'Programar',
        sendNow: 'Enviar ahora',
        saving: 'Guardando...',
        sending: 'Enviando...',
        validationRequired: 'Selecciona un segmento objetivo y completa tanto el asunto como el contenido HTML.',
        validationTestEmail: 'Introduce una dirección de correo válida para la prueba.',
        validationScheduleTime: 'Selecciona una fecha y hora válidas para programar el envío.',
      },
      detail: {
        title: 'Detalles de la difusión',
        from: 'Remitente',
        replyTo: 'Responder a',
        segment: 'Segmento',
        status: 'Estado',
        subject: 'Asunto',
        previewText: 'Texto de vista previa',
        createdAt: 'Creado el',
        scheduledAt: 'Programado para',
        sentAt: 'Enviado el',
        htmlPreview: 'Vista previa HTML aislada',
      },
      confirmSend: {
        title: 'Confirmar envío de difusión',
        message: 'Esta difusión se pondrá en cola de inmediato para todos los contactos suscritos del segmento seleccionado.',
        segmentLabel: 'Segmento objetivo',
        subjectLabel: 'Asunto',
        confirmButton: 'Confirmar y enviar ahora',
      },
      scheduleDialog: {
        title: 'Programar difusión',
        message: 'Elige la fecha y hora en que Resend deberá enviar este borrador.',
        datetimeLabel: 'Fecha y hora de envío',
        confirmButton: 'Programar difusión',
      },
      confirmDeleteBroadcast: {
        title: 'Eliminar difusión',
        message: '¿Seguro que quieres eliminar la difusión «{name}»? Esta acción no se puede deshacer.',
      },
      segments: {
        title: 'Segmentos de Resend',
        description: 'Administra los segmentos de audiencia guardados en tu cuenta de Resend.',
        createPlaceholder: 'Nombre del nuevo segmento (p. ej., Desarrolladores activos)',
        createButton: 'Crear segmento',
        emptyTitle: 'Aún no hay segmentos',
        emptyDesc: 'Crea un segmento aquí o créalo al vuelo mientras sincronizas clientes.',
        copyId: 'Copiar ID',
        copiedId: 'Copiado',
        createdAt: 'Creado',
        delete: 'Eliminar segmento',
        confirmDeleteTitle: 'Eliminar segmento',
        confirmDeleteMessage: '¿Eliminar el segmento «{name}» de Resend? Los contactos permanecen en Resend pero se desvincularán de este segmento.',
      },
      sync: {
        title: 'Sincronizar clientes de Sub2API al segmento',
        description: 'Filtra usuarios activos de Sub2API y sincronízalos en un segmento de Resend para enviar difusiones.',
        targetSegmentLabel: 'Segmento destino',
        modeExisting: 'Segmento existente',
        modeCreateNew: 'Crear segmento nuevo',
        newSegmentNamePlaceholder: 'p. ej., Clientes de pago',
        audienceFilterLabel: 'Filtro de audiencia',
        filters: {
          all_active: 'Todos los usuarios activos',
          positive_balance: 'Clientes de pago / Saldo positivo',
          group: 'Grupo específico',
          recent_active: 'Activos recientemente',
        },
        groupLabel: 'Grupo objetivo',
        groupPlaceholder: 'Selecciona un grupo',
        daysLabel: 'Activos en los últimos',
        daysUnit: 'días',
        limitLabel: 'Límite máximo de contactos',
        limitHint: 'Límite de seguridad por sincronización (1 a 5.000).',
        previewButton: 'Previsualizar usuarios',
        previewing: 'Previsualizando...',
        syncButton: 'Sincronizar con Resend',
        syncing: 'Sincronizando...',
        unsubscribeNote: 'Los contactos que ya se dieron de baja en Resend se respetan estrictamente y nunca volverán a suscribirse.',
        previewMatchedCount: '{count} usuarios coincidentes encontrados',
        previewSampleLabel: 'Correos de muestra:',
        freeTierWarning: 'Supera el plan gratuito de Resend ({limit} contactos)',
        resultTitle: 'Resumen de sincronización — {segment}',
        metrics: {
          totalMatched: 'Coincidencias',
          created: 'Creados',
          linkedExisting: 'Vinculados',
          preservedUnsubscribed: 'Bajas respetadas',
          skippedInvalid: 'Inválidos omitidos',
          failed: 'Fallidos',
        },
        errorsTitle: 'Errores parciales de sincronización (censurados):',
        validationTarget: 'Selecciona un segmento existente o escribe el nombre de uno nuevo.',
        validationGroup: 'Selecciona un grupo para el filtro por grupo.',
        statusRunning: 'Sincronizando en segundo plano',
        statusCompleted: 'Completado',
        statusFailed: 'Fallido',
        statusCancelled: 'Cancelado',
        progressLabel: '{processed} / {total} procesados',
        cancelButton: 'Cancelar sincronización',
        cancelling: 'Cancelando...',
        backgroundHint: 'La sincronización se ejecuta de forma asíncrona en segundo plano. Puedes recargar o salir de esta página sin interrumpirla.',
      },
      directBatch: {
        bannerTitle: 'Sin usar contactos de Resend — Envío con Resend Batch API',
        bannerDesc: 'Envía correos directamente a los usuarios filtrados de Sub2API en lotes de 100 usando tu cuota de envío (p. ej. 50.000/mes), evitando el límite de 1.000 contactos. Cada correo incluye cabecera y enlace RFC 8058 de baja en un clic.',
        audienceTitle: '1. Audiencia objetivo',
        audienceDesc: 'Filtra usuarios activos directamente desde tu base de datos. Los usuarios dados de baja se excluyen automáticamente.',
        limitLabel: 'Límite máximo de envío',
        limitHint: 'Límite de seguridad por ejecución (1 a 50.000 destinatarios).',
        previewButton: 'Previsualizar destinatarios',
        previewing: 'Calculando...',
        previewSummary: '{eligible} destinatarios elegibles · {batches} lotes ({batchSize}/lote)',
        previewSkippedUnsub: '{count} dados de baja omitidos',
        previewSkippedInvalid: '{count} inválidos omitidos',
        composerTitle: '2. Redactar y enviar lote directo',
        composerDesc: 'Admite etiquetas de nombre y enlace de baja en un clic. Envía una prueba primero antes de iniciar el lote.',
        launchButton: 'Iniciar envío directo por lotes',
        launching: 'Iniciando...',
        validationRequired: 'Completa el asunto y el contenido HTML antes de enviar.',
        confirmTitle: 'Confirmar envío directo por lotes',
        confirmMessage: 'Se iniciará un trabajo en segundo plano para enviar correos mediante Resend Batch API (0 contactos usados).',
        confirmAudienceLabel: 'Filtro de audiencia',
        confirmEstimatedLabel: 'Destinatarios estimados',
        confirmSubjectLabel: 'Asunto',
        confirmButton: 'Confirmar e iniciar envío',
        progressTitle: 'Progreso del envío directo',
        progressBatches: 'Lotes {completed} / {total}',
        backgroundHint: 'El envío por lotes se ejecuta en segundo plano en el servidor. Puedes actualizar o cerrar esta página.',
        cancelButton: 'Cancelar envío',
        cancelling: 'Cancelando...',
        metrics: {
          totalMatched: 'Destinatarios',
          sent: 'Enviados',
          failed: 'Fallidos',
          skippedUnsubscribed: 'Bajas omitidas',
          skippedInvalid: 'Inválidos omitidos',
          batches: 'Lotes',
        },
        historyTitle: 'Envíos directos recientes',
        historyEmpty: 'Aún no hay envíos directos registrados en esta sesión.',
        historyColumns: {
          campaign: 'Campaña / Asunto',
          audience: 'Audiencia',
          progress: 'Entregados',
          status: 'Estado',
          startedAt: 'Inicio',
        },
        statusRunning: 'Enviando en segundo plano',
        statusCompleted: 'Completado',
        statusFailed: 'Fallido',
        statusCancelled: 'Cancelado',
        errorsTitle: 'Errores de lote (censurados):',
      },
      toasts: {
        loadFailed: 'Error al comunicarse con la API de difusiones de Resend',
        broadcastCreatedDraft: 'Difusión guardada como borrador',
        broadcastSent: 'Difusión puesta en cola para envío',
        broadcastScheduled: 'Difusión programada correctamente',
        broadcastDeleted: 'Difusión eliminada',
        testSent: 'Vista previa de prueba enviada a {email} (ID: {id})',
        segmentCreated: 'Segmento «{name}» creado',
        segmentDeleted: 'Segmento eliminado',
        syncCompleted: 'Sincronización finalizada ({created} creados, {linked} vinculados)',
        syncStarted: 'Sincronización en segundo plano iniciada ({total} coincidentes)',
        syncCancelled: 'Sincronización de contactos cancelada',
        directBatchStarted: 'Envío directo iniciado ({total} destinatarios en {batches} lotes)',
        directBatchCompleted: 'Envío directo completado ({sent} enviados, {failed} fallidos)',
        directBatchCancelled: 'Envío directo cancelado',
        directBatchEmpty: 'No hay destinatarios elegibles para este filtro',
      },
    }
  },
  keys: {
    title: 'Claves API'
  },
  planOps: {
    tags: {
      recommended: 'Recomendado',
      popular: 'Popular',
      new: 'Nuevo'
    }
  },
  availableChannels: {
    pricing: {
      videoPrice: 'Precio de video',
      unitPerSecond: '/ segundo'
    }
  },
  payment: {
    methods: {
      bepusdt_local: 'USDT en cadena',
      waffo: 'Waffo Pancake'
    },
    qr: {
      cryptoTitle: 'Pago con USDT / USDC',
      cryptoHint: 'Escanea con tu billetera cripto o abre la página de pago',
      renderFailed: 'No se pudo generar el código QR.',
      openHere: 'Abrir página de pago'
    },
    errors: {
      USDT_NETWORK_REQUIRED: 'Selecciona una red USDT antes de crear el pedido.',
      USDT_UNAVAILABLE: 'El pago integrado con USDT no está disponible para esta red.'
    },
    planCard: {
      windowLimit: 'Ventana de ráfaga',
      extraUsageSupported: 'Uso adicional disponible',
      waffoAutoRenew: 'Renovación auto. Waffo'
    },
    admin: {
      windowLimit: 'Ventana de ráfaga',
      extraUsage: 'Uso adicional',
      extraUsageSupported: 'Disponible',
      extraUsageDisabled: 'Desactivado',
      waffoProductId: 'ID de producto de suscripción Waffo (opcional)',
      waffoProductIdPlaceholder: 'PRD_... (dejar vacío para pago único)',
      waffoProductIdHint: 'Si se configura, el pago con Waffo usará este producto de suscripción recurrente de Waffo Pancake para renovar automáticamente cada ciclo.'
    }
  },
  subscriptionProgress: {
    windowShort: '{hours}h'
  },
  userSubscriptions: {
    rollingWindow: 'Ventana móvil ({hours} h)',
    extraUsageTitle: 'Uso adicional (desbordamiento por pago según uso)',
    extraUsageDesc: 'Cuando se alcanza el límite de tu suscripción, las solicitudes se facturan automáticamente a tu saldo prepago en lugar de devolver HTTP 429.',
    extraUsageOn: 'Activado',
    extraUsageOff: 'Desactivado',
    extraUsageEnabled: 'Uso adicional activado — las solicitudes que excedan la cuota se cobrarán de tu saldo',
    extraUsageDisabled: 'Uso adicional desactivado',
    extraUsageUpdateFailed: 'No se pudo actualizar la configuración de uso adicional',
    autoRenewTitle: 'Renovación automática',
    autoRenewOn: 'Activada',
    autoRenewOff: 'Desactivada',
    autoRenewWalletDesc: 'Renueva automáticamente antes de vencer usando primero el saldo de tu cartera o, si es insuficiente, tu tarjeta guardada.',
    autoRenewWaffoActive: 'Renovación auto. Waffo',
    autoRenewWaffoPastDue: 'Pago vencido',
    autoRenewWaffoCanceling: 'Se cancelará al final del periodo',
    autoRenewWaffoDesc: 'Esta suscripción se cobra automáticamente con Waffo. Administra el método de pago o cancela la renovación en el portal de Waffo.',
    manageInWaffoPortal: 'Administrar en el portal de Waffo',
    autoRenewPlanLabel: 'Plan de renovación',
    autoRenewEnabled: 'Renovación automática activada',
    autoRenewDisabled: 'Renovación automática desactivada',
    autoRenewUpdateFailed: 'No se pudo actualizar la renovación automática',
    waffoPortalOpenFailed: 'No se pudo abrir el portal de facturación de Waffo',
    autoRenewLastError: 'Último error de renovación automática: {error}'
  },
  usdt: {
    network: 'Red',
    scan: 'Escanea con tu billetera o copia esta dirección',
    copy: 'Copiar dirección',
    status: {
      disabled: 'Desactivado',
      healthy: 'Saludable',
      error: 'Error'
    },
    admin: {
      confirm: 'Requiere {count} confirmaciones de bloque',
      block: 'Bloque verificado',
      saved: 'Configuración de USDT guardada',
      error: 'No se pudo cargar o guardar la configuración de USDT'
    },
    local: {
      title: 'Pago BEpusdt integrado',
      intro: 'Recibe USDT para recargas y suscripciones en una dirección fija. No requiere pasarela externa, clave privada ni frase semilla.',
      key: 'Configura la misma TOTP_ENCRYPTION_KEY persistente en todos los nodos para cifrar las credenciales del endpoint.',
      watching: 'Verificando {count} pedidos',
      enable: 'Aceptar nuevos pedidos',
      contract: 'Contrato del token',
      solid: 'Solo se aceptan transferencias exitosas en bloques consolidados',
      receive: 'Dirección de recepción dedicada',
      keep: 'Endpoint cifrado guardado. Déjalo vacío para conservarlo.',
      tronKey: 'Opcional. Vuelve a ingresarla al cambiar el endpoint.',
      hint: 'Guarda una red a la vez. Desactivarla mantiene en revisión los pagos en curso. Cambia la dirección cuando terminen las comprobaciones. Usa una API de mainnet compatible con consultas de eventos.',
      securityWarning: 'Modo solo lectura: ingresa únicamente una dirección pública de recepción. Nunca pegues claves privadas, frases semilla ni mnemónicos, ni reutilices esta dirección en otros cobros o barridos automáticos.',
      approve: 'Verifiqué la dirección en mainnet, confío en este nodo y uso esta dirección exclusivamente para este cobro, fuera de barridos automáticos.',
      save: 'Guardar configuración de red',
      before: '1 USDT equivale a $1. Se añade una fracción única menor a 0.01 USDT para emparejar el pago y no se acredita al saldo. Usa una billetera que admita seis decimales.',
      exact: 'Importe exacto a recibir, incluida la fracción de emparejamiento',
      copyAmount: 'Copiar importe exacto',
      instruction: 'Envía USDT únicamente en {network}. El QR contiene solo la dirección. Envía el importe exacto en una sola transferencia, pagando las comisiones aparte. Los pagos divididos o inexactos no se acreditan automáticamente.',
      confirmed: 'Transferencia confirmada. Tu pedido está en proceso. No vuelvas a enviar.',
      review: 'Error al completar el pedido. Contacta a soporte con tu número de pedido y hash de transacción. No vuelvas a enviar.',
      waiting: 'Esperando confirmación. Tras enviar, no canceles ni pagues de nuevo. Las comprobaciones continúan si sales de esta página.',
      expired: 'No transfieras ahora. Los pagos minados antes del vencimiento se seguirán verificando. Consulta Mis pedidos para ver el resultado.',
      resume: 'Ver código QR',
      unavailable: 'Este pedido terminó o no está disponible. Revisa Mis pedidos antes de pagar.',
      errors: {
        USDT_BAD_ADDRESS: 'Verifica la dirección de recepción de mainnet y su suma de comprobación.',
        USDT_PROBE_FAILED: 'Comprueba la mainnet, las credenciales del nodo y el permiso para consultar eventos de transferencia.',
        USDT_NODE_REQUIRED: 'Indica el endpoint HTTPS junto con su clave API.',
        USDT_NODE_INVALID: 'Usa un endpoint HTTPS de mainnet válido.',
        USDT_CONFIG_CHANGED: 'La configuración cambió. Actualiza e inténtalo de nuevo.',
        USDT_IN_FLIGHT: 'Espera hasta que finalicen todas las comprobaciones en la dirección anterior.',
        USDT_ADDRESS_CONFLICT: 'Elige una dirección separada fuera de la billetera de depósito directo.',
        USDT_KEY_REQUIRED: 'Configura una TOTP_ENCRYPTION_KEY persistente.',
        USDT_NETWORK_REQUIRED: 'Selecciona una red USDT antes de crear el pedido.',
        USDT_UNAVAILABLE: 'El pago integrado con USDT no está disponible para esta red.'
      }
    }
  },
  festival
}
