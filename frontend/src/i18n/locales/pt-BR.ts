// Public-facing Brazilian Portuguese. Untranslated admin screens fall back to English.
export default {
  publicSite: {
    nav: {
      homeLabel: 'Início de {siteName}',
      mainNavigation: 'Navegação principal',
      console: 'Console',
      models: 'Modelos',
      quickStart: 'Início rápido',
      helpCenter: 'Central de ajuda',
      apiDocs: 'Documentação API',
      enterConsole: 'Abrir console',
      login: 'Entrar',
      register: 'Criar conta',
      lightMode: 'Alternar para modo claro',
      darkMode: 'Alternar para modo escuro',
      openNavigation: 'Abrir navegação',
      closeNavigation: 'Fechar navegação',
      switchLanguage: 'Alterar idioma: {language}'
    },
    footer: {
      subtitle: 'Conecte modelos de IA por uma API unificada com gestão de chaves e acompanhamento de uso para desenvolvedores e equipes.',
      help: 'Ajuda',
      platform: 'Plataforma',
      agreements: 'Termos e políticas',
      contact: 'Contato',
      usage: 'Consultar uso',
      copyright: '© {year} {siteName}. Todos os direitos reservados.',
      notice: 'Use os serviços de IA com responsabilidade e respeite as leis locais e os termos de uso da plataforma.'
    },
    auth: {
      thirdPartyTitle: 'Continuar com outra conta',
      thirdPartyHint: 'Autorização segura pelo seu provedor',
      welcomeDescription: 'Uma única conta para seu espaço de IA. Gerencie chaves, acompanhe o uso e conecte-se a vários modelos.',
      recoveryTitle: 'Recupere o acesso à sua conta',
      recoveryDescription: 'Confirme sua identidade com seu e-mail vinculado e defina uma nova senha para voltar a entrar.',
      passwordTab: 'Senha',
      passkeyTab: 'Chave de acesso',
      loginMethod: 'Escolha um método de acesso',
      passkeyDescription: 'Entre com uma chave de acesso vinculada usando digital, rosto ou bloqueio do dispositivo.',
      registrationClosed: 'Cadastro fechado',
      securityHint: 'Mantenha sua conta e credenciais seguras',
      loginEyebrow: 'ENTRAR',
      registerEyebrow: 'CADASTRAR',
      recoveryEyebrow: 'REDEFINIR SENHA',
      or: 'ou',
      hidePassword: 'Ocultar senha',
      showPassword: 'Mostrar senha',
      loginHeading: 'Acesse sua conta',
      loginSocialSubtitle: 'Escolha uma conta externa ou continue com seu e-mail e senha.',
      loginEmailSubtitle: 'Entre com seu e-mail e senha.',
      loginSubmit: 'Entrar',
      registerHeading: 'Crie sua conta',
      registerSocialSubtitle: 'Escolha uma conta externa ou cadastre-se com seu e-mail.',
      registerEmailSubtitle: 'Crie sua conta usando seu e-mail.',
      registerOAuthOnlySubtitle: 'Cadastre-se usando um provedor de login de terceiros habilitado.',
      registerOAuthOnlyNotice: 'O cadastro direto com e-mail e senha está desativado. Escolha um provedor de terceiros para criar sua conta.',
      registerOAuthOnlyNoProviders: 'O cadastro exclusivo por terceiros está ativado, mas nenhum provedor está disponível no momento. Entre em contato com o administrador.',
      registerSubmit: 'Criar conta',
      forgotHeading: 'Recuperar senha',
      forgotSubtitle: 'Use o e-mail vinculado à sua conta para redefinir a senha.',
      forgotSubmit: 'Enviar e-mail de recuperação'
    },
    market: {
      home: 'Início',
      heading: 'Catálogo de modelos',
      homeTitle: 'Uma API para diversos modelos de IA',
      explore: 'Explorar modelos',
      featured: 'Modelos em destaque',
      featuredDescription: 'Compare modelos e preços entre os grupos disponíveis.',
      overview: 'Modelos por provedor',
      overviewDescription: 'Explore os provedores presentes no catálogo de modelos.',
      availableModels: 'Modelos disponíveis',
      providers: 'Provedores',
      groups: 'Grupos disponíveis',
      search: 'Buscar modelos, provedores ou grupos',
      type: 'Tipo de cobrança',
      allTypes: 'Todos os tipos',
      text: 'Token',
      images: 'Imagem',
      video: 'Vídeo',
      sort: 'Ordenar por',
      defaultSort: 'Taxa do grupo',
      latest: 'Adicionados recentemente',
      byName: 'Nome do modelo',
      input: 'Preço de entrada',
      output: 'Preço de saída',
      cache: 'Preço leitura de cache',
      billing: 'Modo de cobrança',
      details: 'Ver detalhes',
      priceNote: 'Os cartões exibem os preços base do grupo listado. Abra os detalhes para ver outros grupos e regras completas.',
      offerCount: '{count} ofertas de grupo',
      comparisonPriceNote: 'Preços exibidos para horário padrão. Selecione um modelo para ver as regras completas.',
      unitPrice: 'Preço unitário',
      originalPrice: 'Preço original',
      discountedPrice: 'Preço com desconto',
      appliedPrice: 'Seu preço',
      scrollPrices: 'Deslize para ver todos os preços'
    },
    modelDetail: {
      provider: 'Provedor',
      availableGroups: 'Grupos disponíveis',
      apiDescription: 'Copie o ID do modelo e o endpoint para configurar seu cliente.',
      overviewTitle: 'Visão geral do modelo',
      overviewIntro: 'Escolha um grupo para consultar preços e regras de cobrança.',
      pricingSummary: 'Preços base',
      pricingSummaryHint: 'Preços base do grupo selecionado em horário padrão. Veja as regras completas abaixo.',
      fullPricing: 'Regras completas de cobrança',
      pricingUnavailable: 'Preços indisponíveis',
      perMillionTokens: '/ 1M tokens',
      requestUnitPrice: 'Preço por requisição',
      groupInformation: 'Informações do grupo',
      overview: 'Visão geral',
      performance: 'Desempenho',
      api: 'API',
      apiBase: 'URL base da API',
      modelId: 'ID do modelo',
      dynamicBilling: 'Preço dinâmico',
      copy: 'Copiar {item}'
    },
    modelPage: {
      breadcrumbLabel: 'Navegação estrutural',
      breadcrumbPricing: 'Preços de modelos de IA',
      heading: 'Preços e Gateway API do {model}',
      saveVsOfficial: 'Economize {percent}% vs. oficial',
      seoTitle: 'Preços API do {model}',
      seoTitleWithSavings: 'Preços API do {model} — Economize {percent}% vs. oficial',
      seoDescription: 'Acesse {model} ({provider}) por um gateway API unificado com preços transparentes por token, latência ao vivo e chaves API instantâneas.',
      seoDescriptionWithPrice: 'Acesse {model} ({provider}) a partir de {input}/1M na entrada e {output}/1M na saída via gateway API unificado. Métricas TTFT/TPS ao vivo e retenção zero de dados.',
      seoDescriptionWithSavings: 'Acesse {model} ({provider}) e economize {percent}% em relação ao preço oficial — a partir de {input}/1M na entrada e {output}/1M na saída.',
      subtitle: 'Compare preços oficiais e com desconto da {provider}, grupos de roteamento disponíveis, telemetria de latência ao vivo e configuração pronta de API para {model}.',
      ctaPlayground: 'Testar no Playground',
      ctaGetKey: 'Obter chave API',
      ctaQuickstart: 'Guia rápido',
      pricingSectionTitle: 'Preços e ofertas por grupo',
      offersTableTitle: 'Todas as ofertas de grupo disponíveis',
      offersTableHint: 'Compare as tarifas efetivas em todos os grupos de roteamento com {model}.',
      performanceSectionTitle: 'Desempenho e disponibilidade ao vivo',
      apiSectionTitle: 'Configuração rápida de API',
      apiSectionSubtitle: 'Use esta URL base do gateway e o ID do modelo no OpenAI SDK, Anthropic SDK, Claude Code, Codex CLI ou Cursor.',
      curlExampleLabel: 'Exemplo cURL',
      copyCurl: 'Copiar cURL',
      relatedTitle: 'Modelos de IA relacionados',
      relatedSubtitle: 'Compare preços e desempenho ao vivo de outros modelos na {siteName}.',
      notFoundTitle: 'Modelo não encontrado',
      notFoundDescription: 'Não encontramos "{model}" no catálogo público de modelos. Ele pode ter sido renomeado, descontinuado ou exigir login.',
      backToCatalog: 'Explorar todos os modelos de IA',
      backToHome: 'Voltar para o início',
      loadErrorTitle: 'Não foi possível carregar os preços do modelo',
      loadErrorDescription: 'Não foi possível acessar o catálogo de modelos agora. Tente novamente.',
      pageLink: 'Página de preços',
      openDedicatedPage: 'Abrir página dedicada de preços para {model}'
    },
    performance: {
      range: 'Período',
      ranges: {
        '24h': 'Últimas 24 horas',
        '7d': 'Últimos 7 dias',
        '30d': 'Últimos 30 dias'
      },
      autoRefresh: 'Atualização automática',
      refresh: 'Atualizar agora',
      updatedAt: 'Atualizado às {time}',
      allGroups: 'Todos os grupos',
      group: 'Grupo',
      tps: 'TPS',
      tpsHint: 'Tokens de saída por segundo',
      averageLatency: 'Latência média',
      latencyHint: 'Do início da requisição até a conclusão da resposta',
      successRate: 'Taxa de sucesso',
      successRateHint: 'No período e grupo selecionados',
      averageTtft: 'Tempo médio até o primeiro token',
      groupTitle: 'Desempenho por grupo',
      groupDescription: 'Latência média, TTFT, TPS e taxa de sucesso',
      latencyTitle: 'Tendência de latência ({range})',
      latencyDescription: 'Tempo médio até o primeiro token',
      availabilityTitle: 'Disponibilidade ({range})',
      availabilityDescription: 'A taxa de sucesso desconsidera erros ignorados pelo monitor e inclui o intervalo atual.',
      incidents: '{count} intervalos afetados',
      failures: '{count} requisições com falha',
      abnormal: 'Intervalo afetado',
      noData: 'Sem dados',
      loading: 'Carregando dados de desempenho…',
      loadError: 'Não foi possível carregar os dados de desempenho',
      retry: 'Tentar novamente'
    },
    models: {
      filter: 'Filtrar',
      searchLabel: 'Buscar modelos',
      searchPlaceholder: 'Buscar modelos...',
      title: 'Modelos',
      subtitle: 'Descubra, compare e escolha o modelo de IA ideal para você',
      priceDescription: 'Notas de preço',
      allProviders: 'Todos os provedores',
      modelCount: '{count} modelos',
      groupCount: '{count} grupos',
      exportCsv: 'Exportar CSV',
      exportCsvLabel: 'Exportar modelos atuais como CSV',
      rate: 'Taxa',
      viewMode: 'Visualização',
      cardView: 'Cartões',
      tableView: 'Tabela',
      clearFilters: 'Limpar filtros',
      copyName: 'Copiar nome do modelo',
      copyNameLabel: 'Copiar o nome do modelo {model}',
      priceDetails: 'Ver detalhes de preço',
      priceDetailsLabel: 'Ver detalhes de preço de {model}',
      mediaPriceLabel: 'Preço unitário em período padrão',
      tokenPriceLabel: 'Preços de entrada e saída por milhão de tokens em período padrão',
      tieredPricing: 'Preços por faixa',
      timePricing: 'Preços por horário',
      subscription: 'Assinatura',
      exclusive: 'Exclusivo',
      priceNote: 'Os cartões exibem preços base em horário padrão. Selecione um modelo para ver cache, faixas e horários.',
      filterModels: 'Filtrar modelos',
      closeFilters: 'Fechar filtros',
      provider: 'Provedor',
      group: 'Grupo',
      allGroups: 'Todos os grupos',
      baseContextPrice: 'Este grupo usa o preço base de contexto.',
      allRates: 'Todas as taxas',
      resetFilters: 'Redefinir filtros',
      showModels: 'Ver {count} modelos',
      modelDetails: 'Detalhes do modelo',
      closeDetails: 'Fechar detalhes do modelo',
      imageBilling: 'Por imagem',
      videoBilling: 'Cobrança de vídeo',
      requestBilling: 'Por requisição',
      tokenBilling: 'Por uso',
      inputLabel: 'Entrada ',
      outputLabel: 'Saída ',
      csv: {
        provider: 'Provedor',
        model: 'Modelo',
        group: 'Grupo',
        billingMode: 'Modo de cobrança',
        effectiveRate: 'Taxa efetiva',
        inputPrice: 'Preço entrada canal USD/token',
        outputPrice: 'Preço saída canal USD/token',
        cacheWritePrice: 'Preço gravação cache canal USD/token',
        cacheReadPrice: 'Preço leitura cache canal USD/token',
        requestPrice: 'Preço por requisição canal USD',
        pricing: 'JSON completo de preços do canal',
        longContextBasis: 'Base de preço contexto longo',
        timePricing: 'JSON de preços por horário',
        peakPricing: 'JSON de preços em horário de pico',
        officialPricing: 'JSON de preços oficiais de referência'
      }
    }
  },
  publicHome: {
    documentTitle: 'Início',
    siteSubtitle: 'Plataforma Gateway de API de IA',
    announcement: {
      newModel: 'Novo modelo',
      label: 'Explorar o novo modelo {model}',
      unifiedApi: 'Uma só API',
      simplifyDevelopment: 'Crie aplicações de IA com facilidade'
    },
    hero: {
      title: 'Apenas uma API',
      subtitle: 'Conecte-se aos principais modelos do mundo',
      description: 'Acesse os melhores modelos de IA por meio de uma única API. Menos tempo configurando integrações e mais tempo construindo suas ideias.'
    },
    actions: {
      dashboard: 'Abrir console',
      getStarted: 'Começar',
      documentation: 'Documentação'
    },
    getStarted: {
      title: 'Comece com {siteName}',
      description: 'Crie uma chave de API para chamar seus modelos escolhidos a partir da sua aplicação.'
    },
    services: {
      eyebrow: 'Feito para desenvolvedores',
      title: 'Tudo o que você precisa para construir',
      description: 'Do acesso aos modelos ao controle de uso para cada projeto',
      unifiedApi: {
        title: 'Acesso unificado por API',
        description: 'Conecte provedores por um único gateway usando formatos de API familiares.'
      },
      modelSelection: {
        title: 'Seleção flexível de modelos',
        description: 'Escolha os modelos disponíveis na sua conta para chat, código e criação.'
      },
      usage: {
        title: 'Uso em detalhes',
        description: 'Acompanhe requisições, tokens consumidos e custos no console.'
      },
      costs: {
        title: 'Custos claros e previsíveis',
        description: 'Planeje chamadas de acordo com os preços por modelo, uso real e cotas.'
      },
      keys: {
        title: 'Chaves de API dedicadas',
        description: 'Crie e gerencie chaves com permissões e cotas por aplicação.'
      },
      multimodal: {
        title: 'Experiências multimodais',
        description: 'Leve texto, imagens e outros recursos suportados para seus produtos.'
      }
    },
    quickstart: {
      eyebrow: 'Início rápido',
      title: 'Conecte em poucas linhas de código',
      description: 'Mantenha seu fluxo atual e adicione IA ao seu app em três etapas',
      dashboard: {
        title: 'Abra seu console',
        description: 'Veja sua conta e comece a gerenciar seus serviços de IA.'
      },
      register: {
        title: 'Crie sua conta',
        description: 'Cadastre-se para gerenciar modelos e requisições no console.'
      },
      login: {
        title: 'Entre na sua conta',
        description: 'Faça login para gerenciar modelos e requisições no console.'
      },
      createKey: {
        title: 'Crie uma chave de API',
        description: 'Gere uma chave dedicada e defina permissões e cota.'
      },
      connectApp: {
        title: 'Conecte sua aplicação',
        description: 'Configure o endpoint e a chave e escolha um modelo disponível.'
      },
      apiEndpoint: 'Endpoint da API',
      copyEndpoint: 'Copiar endpoint da API'
    },
    examples: {
      protocolsLabel: 'Exemplos de protocolos de API',
      protocols: {
        chat: 'Chat',
        responses: 'Responses',
        claude: 'Claude',
        gemini: 'Gemini'
      },
      request: 'REQUISIÇÃO',
      response: 'RESPOSTA',
      copy: 'Copiar',
      copied: 'Copiado',
      copyRequest: 'Copiar exemplo de requisição',
      requestCopied: 'Exemplo de requisição copiado',
      requestLabel: 'Formato de requisição de exemplo',
      responseLabel: 'Formato de resposta de exemplo',
      example: 'Exemplo',
      note: 'Apenas exemplo de formato. Substitua a chave e o ID do modelo pelos seus.',
      prompt: 'Olá!',
      reply: 'Olá! Como posso ajudar você hoje?'
    },
    applications: {
      eyebrow: 'Feito para suas ideias',
      title: 'Uma plataforma, possibilidades infinitas',
      description: 'Do trabalho diário ao seu próximo produto',
      chat: {
        title: 'Conversas com IA',
        description: 'Crie assistentes, atendimento ao cliente e bases de conhecimento naturais.'
      },
      coding: {
        title: 'Desenvolvimento de software',
        description: 'Gere, entenda e depure código para acelerar sua equipe.'
      },
      writing: {
        title: 'Criação de conteúdo',
        description: 'Transforme ideias em textos com apoio para redigir, traduzir e organizar.'
      },
      images: {
        title: 'Geração de imagens',
        description: 'Transforme ideias em visuais com os modelos de imagem disponíveis.'
      },
      analysis: {
        title: 'Análise de dados',
        description: 'Resuma informações complexas, extraia detalhes e interprete dados.'
      }
    },
    capabilities: {
      label: 'Recursos da plataforma',
      unifiedApi: {
        title: 'Uma conexão',
        description: 'Compatível com os principais protocolos de API'
      },
      models: {
        title: 'Sua escolha',
        description: 'Escolha os modelos certos para sua necessidade'
      },
      usage: {
        title: 'Uso transparente',
        description: 'Acompanhe requisições e custos'
      },
      control: {
        title: 'Seu controle',
        description: 'Gerencie chaves e cotas em um só lugar'
      }
    }
  },
  modelPlaza: {
    title: 'Praça de modelos',
    description: 'Explore modelos disponíveis e preços por grupo',
    loading: 'Carregando...',
    empty: 'Nenhum grupo para exibir',
    loadFailed: 'Falha ao carregar a praça de modelos',
    noSearchResult: 'Nenhum modelo encontrado',
    anonymousHint: 'Exibindo modelos públicos. Modelos principais adicionais, grupos exclusivos e tarifas pessoais podem ficar disponíveis após entrar.',
    filters: {
      platformLabel: 'Plataforma',
      groupLabel: 'Grupo',
      rateLabel: 'Taxa',
      modelLabel: 'Modelo',
      searchPlaceholder: 'Buscar modelos',
      all: 'Todos'
    },
    badges: {
      exclusive: 'Exclusivo',
      subscription: 'Assinatura'
    },
    detail: {
      noModels: 'Nenhum modelo configurado para este grupo',
      noPricing: 'Preços não configurados',
      peakNote: 'Horário de pico {window}: multiplicador ×{multiplier}',
      longContextDisabledNote: 'A cobrança escalonada de contexto longo está desativada neste grupo: chamadas acima do limite usam a faixa base'
    },
    table: {
      model: 'Modelo',
      input: 'Entrada',
      output: 'Saída',
      cache: 'Cache',
      cacheWrite: 'Gravação',
      cacheRead: 'Leitura',
      cacheWriteShort: 'G',
      cacheReadShort: 'L',
      tierHint: 'A requisição inteira é cobrada na faixa correspondente ao contexto total (entrada + gravação de cache + leitura de cache)',
      tierHintMarginal: 'Apenas a parcela acima do limite é cobrada nesta faixa; a saída não muda',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: 'Quando o esforço de raciocínio enviado é {effort}, cobrança e cota são multiplicadas por {multiplier}. Níveis não configurados usam 1×',
      marginalBadge: 'faixas só excedente',
      timePricingRowHint: 'Requisições neste horário ({timezone}) seguem os preços desta linha',
      timePricingRowHintWeekdays: 'Apenas em dias úteis (seg–sex), requisições neste horário ({timezone}) usam esta linha; fins de semana usam preços padrão',
      timePricingRowHintPeak: '; os preços desta linha não incluem pico — quando sobreposto a {window}, o trecho recebe adicional ×{multiplier}',
      timePricingWeekdays: 'Dias úteis',
      timePricingRateHint: 'Taxa efetiva {rate} × multiplicador de horário {multiplier}',
      paidPrice: 'Seu preço (com desconto)',
      officialPrice: 'Preço oficial',
      rate: 'Taxa',
      unitPerMillion: '$ / 1M tokens',
      perUnitRequest: '/ requisição',
      perUnitImage: '/ imagem',
      perRequest: 'Por requisição',
      perImage: 'Por imagem',
      copyModelId: 'Copiar ID do modelo {model}'
    },
    nav: {
      login: 'Entrar',
      backToDashboard: 'Voltar ao console'
    }
  },
  pagination: {
    previous: 'Anterior',
    next: 'Próxima'
  },
  common: {
    loading: 'Carregando...',
    submitting: 'Enviando...',
    justNow: 'agora mesmo',
    peakRateTooltip: 'Tarifa de pico: {window}',
    peakRateImageNote: '; tokens de imagem cobrados por token também são afetados; a cobrança por imagem não muda',
    save: 'Salvar',
    saved: 'Salvo com sucesso',
    deleted: 'Excluído com sucesso',
    cancel: 'Cancelar',
    delete: 'Excluir',
    edit: 'Editar',
    create: 'Criar',
    apply: 'Aplicar',
    clear: 'Limpar',
    creating: 'Criando...',
    required: 'Obrigatório',
    sending: 'Enviando...',
    tryAgain: 'Tente novamente',
    update: 'Atualizar',
    confirm: 'Confirmar',
    reset: 'Redefinir',
    search: 'Buscar',
    filter: 'Filtrar',
    export: 'Exportar',
    import: 'Importar',
    actions: 'Ações',
    status: 'Status',
    name: 'Nome',
    email: 'E-mail',
    password: 'Senha',
    submit: 'Enviar',
    back: 'Voltar',
    next: 'Próximo',
    yes: 'Sim',
    no: 'Não',
    all: 'Todos',
    none: 'Nenhum',
    selectAll: 'Selecionar tudo',
    noData: 'Sem dados',
    expand: 'Expandir',
    collapse: 'Recolher',
    success: 'Sucesso',
    error: 'Erro',
    critical: 'Crítico',
    warning: 'Aviso',
    info: 'Informação',
    active: 'Ativo',
    inactive: 'Inativo',
    more: 'Mais',
    close: 'Fechar',
    toggleMenu: 'Alternar menu',
    userMenu: 'Menu do usuário',
    pageNotFound: 'Página não encontrada',
    enabled: 'Ativado',
    disabled: 'Desativado',
    total: 'Total',
    balance: 'Saldo',
    availableBalance: 'Saldo disponível',
    frozenBalance: 'Saldo congelado',
    totalBalance: 'Saldo total',
    available: 'Disponível',
    copiedToClipboard: 'Copiado para a área de transferência',
    copied: 'Copiado',
    copyFailed: 'Falha ao copiar',
    verifying: 'Verificando...',
    processing: 'Processando...',
    contactSupport: 'Contatar suporte',
    add: 'Adicionar',
    invalidEmail: 'Digite um endereço de e-mail válido',
    optional: 'opcional',
    selectOption: 'Selecione uma opção',
    searchPlaceholder: 'Buscar...',
    noOptionsFound: 'Nenhuma opção encontrada',
    noGroupsAvailable: 'Nenhum grupo disponível',
    unknownError: 'Ocorreu um erro desconhecido',
    saving: 'Salvando...',
    selectedCount: '({count} selecionados)',
    refresh: 'Atualizar',
    autoRefresh: {
      title: 'Atualização automática',
      enable: 'Ativar atualização automática',
      countdown: 'Atualização automática: {seconds}s',
      seconds: '{n} segundos'
    },
    view: 'Ver',
    settings: 'Configurações',
    chooseFile: 'Escolher arquivo',
    upload: 'Enviar arquivo',
    remove: 'Remover',
    noFileSelected: 'Nenhum arquivo selecionado',
    selectedFile: 'Selecionado: {name}',
    fileReadFailed: 'Falha ao ler arquivo',
    selectImageFile: 'Selecione um arquivo de imagem',
    fileTooLargeKb: 'Arquivo muito grande ({size} KB), máximo {max} KB',
    copy: 'Copiar',
    notAvailable: 'N/D',
    now: 'Agora',
    today: 'Hoje',
    tomorrow: 'Amanhã',
    unknown: 'Desconhecido',
    minutes: 'min',
    time: {
      never: 'Nunca',
      justNow: 'Agora mesmo',
      minutesAgo: 'há {n} min',
      hoursAgo: 'há {n} h',
      daysAgo: 'há {n} d',
      countdown: {
        daysHours: '{d}d {h}h',
        hoursMinutes: '{h}h {m}m',
        minutes: '{m}m',
        withSuffix: '{time} restantes'
      }
    }
  },
  docs: {
    title: 'Documentação',
    adminTitle: 'Gestão de documentação',
    console: 'Console',
    categories: 'Categorias',
    onThisPage: 'Nesta página',
    search: 'Buscar docs',
    searchPlaceholder: 'Pesquisar em toda a documentação',
    searchHint: 'Busque títulos, artigos e exemplos de código.',
    noResults: 'Nenhum documento encontrado',
    notFound: 'Este documento não está disponível',
    empty: 'Ainda não há documentos publicados',
    unavailable: 'Este modo do site restringe o acesso à documentação',
    loadFailed: 'Não foi possível carregar a documentação',
    retry: 'Tentar novamente',
    back: 'Voltar à documentação',
    public: 'Público',
    authenticated: 'Usuários autenticados',
    previous: 'Anterior',
    next: 'Próximo',
    more: 'Continuar lendo',
    copy: 'Copiar',
    copied: 'Copiado',
    copyFailed: 'Falha ao copiar',
    note: 'Nota',
    tip: 'Dica',
    important: 'Importante',
    warning: 'Aviso',
    caution: 'Cuidado',
    articles: 'Artigos',
    categoryTranslateAll: 'Traduzir todas as categorias',
    categoryI18nTitle: 'Nomes localizados da categoria',
    categoryI18nHint: 'Deixe em branco para usar o nome padrão.',
    categoryAutoTranslate: 'Traduzir automaticamente',
    categoryTranslating: 'Traduzindo...',
    categoryTranslateProgress: 'Traduzindo categorias ({current}/{total})...',
    categoryTranslateSuccess: 'Traduções preenchidas. Salve para aplicar.',
    categoryTranslateFailed: 'Falha ao traduzir categorias. Verifique as configurações de tradução.',
    categoryTranslateAllSuccess: 'Categorias traduzidas: {translated} atualizadas, {skipped} ignoradas.',
    categoryTranslateAllWithErrors: 'Categorias traduzidas com erros: {translated} atualizadas, {skipped} ignoradas, {failed} com falha.',
    translation: {
      title: 'Traduções do artigo',
      hint: 'Traduz o título, resumo, campos de SEO e Markdown salvos usando o provedor configurado (Bilibili ou OpenAI). As traduções rodam em segundo plano e vão ao ar ao publicar.',
      settings: 'Configurações de tradução',
      source: 'Idioma de origem',
      queue: 'Enfileirar traduções',
      queueing: 'Enfileirando...',
      selectAll: 'Selecionar tudo',
      selectNone: 'Limpar seleção',
      missing: 'Não traduzido',
      queued: 'Na fila',
      running: 'Traduzindo',
      ready: 'Pronto',
      live: 'Publicado',
      stale: 'Origem atualizada',
      failed: 'Falhou',
      retrying: 'Tentando novamente',
      open: 'Ver tradução',
      statusFailed: 'Não foi possível carregar o status das traduções.',
      queuedToast: 'Traduções enviadas para a fila. Elas serão executadas em segundo plano.',
      availableLanguages: 'Também disponível em'
    }
  },
  home: {
    viewOnGithub: 'Ver no GitHub',
    viewDocs: 'Ver documentação',
    docs: 'Docs',
    switchToLight: 'Modo claro',
    switchToDark: 'Modo escuro',
    dashboard: 'Painel',
    login: 'Entrar',
    getStarted: 'Começar',
    goToDashboard: 'Ir ao painel'
  },
  operations: {
    sourceQuestion: 'Como você nos conheceu?',
    optional: 'Opcional',
    noSourceSelected: 'Prefiro não responder',
    sourceNote: 'Conte onde você ouviu falar de nós',
    sourceLabels: {
      google: 'Busca no Google',
      bing: 'Busca no Bing',
      friend: 'Indicação de amigo',
      blog_forum: 'Blog ou fórum técnico',
      other: 'Outro',
      unknown: 'Não informado'
    },
    notifications: 'Central de notificações',
    notificationHistory: 'Todas as notificações',
    notificationPreferences: 'Notificações de grupos',
    notificationPreferencesHint: 'Escolha de quais grupos deseja receber avisos de lançamento, descontinuação e alteração de preços.',
    subscribed: 'Inscrito',
    unsubscribed: 'Não inscrito',
    noAvailableGroups: 'Nenhum grupo disponível.',
    subscriptionGroup: 'Grupo de assinatura',
    standardBalanceGroup: 'Grupo de saldo padrão',
    notificationGroup: 'Grupo',
    groupPreferencesPartial: 'Alguns grupos não puderam ser carregados.',
    clearGroupFilter: 'Limpar filtro de grupo',
    kind: {
      price_increase: 'Aumento de preço',
      price_decrease: 'Redução de preço',
      new_plan: 'Novo plano',
      plan_unlisted: 'Plano removido',
      new_group: 'Novo grupo',
      group_unlisted: 'Grupo removido',
      system: 'Aviso do sistema',
      activity: 'Evento'
    },
    unreadOnly: 'Apenas não lidas',
    audienceModes: {
      all: 'Todos os usuários',
      groups: 'Grupos selecionados',
      users: 'Usuários selecionados'
    },
    selectGroups: 'Selecione um ou mais grupos',
    invalidAudience: 'Selecione ao menos um grupo ou informe IDs de usuário válidos.',
    linkedTarget: 'Grupo ou plano vinculado',
    linkedPlan: 'Planos de assinatura',
    noLinkedTarget: 'Nenhum grupo ou plano vinculado',
    selectStandardGroup: 'Selecione um grupo de saldo padrão',
    openPlan: 'Ver plano de assinatura',
    openGroup: 'Ver grupo',
    groupUnavailable: 'Este grupo está indisponível no momento.',
    standardRateMultiplier: 'Multiplicador de taxa base',
    noNotifications: 'Sem notificações',
    planUnavailable: 'Este plano de assinatura está indisponível no momento.',
    unreadCount: 'Não lidas'
  },
  channelStatus: {
    websiteStatus: 'Status do site',
    uptime: {
      up: 'Operacional',
      down: 'Erro',
      maintenance: 'Manutenção',
      unknown: 'Desconhecido'
    },
    opensInNewTab: '(abre em nova aba)'
  },
  nav: {
    dashboard: 'Painel',
    emailBroadcasts: 'Broadcasts de e-mail',
    apiKeys: 'Chaves de API',
    playground: 'Playground',
    playgroundDescription: 'Teste modelos de IA ao vivo com telemetria em streaming e estimativa de economia',
    teams: 'Equipes',
    teamsDescription: 'Compartilhe um saldo USD com limites de gasto por membro e acompanhamento de uso',
    usage: 'Uso',
    profile: 'Perfil',
    modelPlaza: 'Praça de modelos',
    lightMode: 'Modo claro',
    darkMode: 'Modo escuro',
    collapse: 'Recolher',
    expand: 'Expandir',
    logout: 'Sair',
    docs: 'Docs',
    channelStatus: 'Status dos canais',
    recharge: 'Recarregar',
    mySubscriptions: 'Minhas assinaturas',
    sections: {
      overview: 'Visão geral',
      resources: 'Recursos',
      operations: 'Operações',
      system: 'Sistema',
      workspace: 'Espaço de trabalho',
      services: 'Serviços',
      billing: 'Cobrança e recompensas',
      account: 'Conta'
    }
  },
  errors: {
    pageNotFound: 'Página não encontrada',
    pageNotFoundDescription: 'A página que você procura não existe ou foi movida.',
    goBack: 'Voltar',
    goToDashboard: 'Ir para o painel',
    goToHome: 'Ir para o início',
    needHelp: 'Precisa de ajuda?',
    contactSupport: 'Falar com o suporte'
  },
  seo: {
    home: {
      title: 'Gateway de API de IA Unificado para Claude, GPT e Gemini',
      description: 'Acesse Claude, GPT e Gemini por uma API compatível com OpenAI e Anthropic. Funciona com Claude Code, Cursor e Codex CLI com preços com desconto e Zero Retenção de Dados.'
    },
    market: {
      title: 'Preços de Modelos de IA e Comparativo de API',
      description: 'Compare os preços de tokens de entrada, saída e cache dos modelos de IA públicos. Faça login para ver os modelos e tarifas disponíveis para sua conta.'
    },
    docs: {
      title: 'Documentação da API',
      description: 'Conecte-se à API unificada de IA, configure os SDKs OpenAI, Anthropic e Gemini, integre agentes de código e gerencie chaves de API.'
    },
    quickstart: {
      title: 'Guia de Início Rápido — Claude Code, Cursor e Codex CLI',
      description: 'Vá da criação da chave de API à primeira requisição em streaming em minutos. Guias prontos para Claude Code, Cursor, Codex CLI e SDKs.'
    },
    status: {
      title: 'Status do Serviço',
      description: 'Acompanhe em tempo real a disponibilidade do gateway de API, a prontidão do ingress e a latência dos endpoints de inferência.'
    },
    support: {
      title: 'Suporte e Central de Ajuda',
      description: 'Obtenha suporte técnico e de cobrança com diagnóstico por Request ID, links de documentação e canais de atendimento.'
    },
    terms: {
      title: 'Termos e Acordos do Cliente',
      description: 'Consulte os termos de serviço, políticas de uso aceitável e acordos legais aplicáveis ao uso do gateway de API.'
    },
    privacy: {
      title: 'Política de Privacidade e Zero Retenção de Dados',
      description: 'Saiba como protegemos sua privacidade com Zero Retenção de Dados para prompts e respostas da API, logs mínimos de cobrança e controles de privacidade.'
    },
    refundPolicy: {
      title: 'Política de Reembolso',
      description: 'Regras claras para reembolso de créditos pré-pagos não utilizados, solicitação em autoatendimento, elegibilidade e prazos de processamento.'
    },
    tokushoho: {
      title: 'Divulgação Comercial do Japão (Tokushoho)',
      description: 'Divulgação comercial obrigatória para clientes no Japão (Tokushoho), incluindo dados do operador, preços, formas de pagamento, entrega e reembolsos.'
    }
  },
  themeConfig: {
    title: 'Configurações de tema',
    description: 'Personalize aparência, esquema de cores, bordas, fonte e layout.',
    openSettings: 'Configurações de tema',
    theme: 'Tema',
    appearance: 'Aparência',
    modes: {
      system: 'Sistema',
      light: 'Claro',
      dark: 'Escuro'
    },
    colorPreset: 'Paleta de cores',
    presets: {
      default: 'Padrão',
      anthropic: 'Anthropic',
      roseGarden: 'Jardim de rosas',
      lakeView: 'Vista do lago',
      sunsetGlow: 'Pôr do sol',
      forestWhisper: 'Floresta',
      oceanBreeze: 'Brisa do mar',
      lavenderDream: 'Lavanda',
      neutral: 'Neutro'
    },
    radius: 'Raio da borda',
    radiusOptions: {
      none: '0',
      sm: 'SM',
      md: 'MD',
      lg: 'LG'
    },
    font: 'Fonte',
    fontOptions: {
      system: 'Sistema',
      sans: 'Sans',
      serif: 'Serif'
    },
    sidebarStyle: 'Estilo da barra lateral',
    sidebarVariants: {
      inset: 'Embutida',
      floating: 'Flutuante',
      sidebar: 'Clássica'
    },
    reset: 'Restaurar padrão'
  },
  commandMenu: {
    title: 'Menu de comandos',
    placeholder: 'Buscar páginas ou comandos...',
    empty: 'Nenhum resultado encontrado.',
    groups: {
      navigation: 'Navegação',
      theme: 'Tema'
    },
    actions: {
      switchToLight: 'Alternar para modo claro',
      switchToDark: 'Alternar para modo escuro',
      switchToSystem: 'Seguir tema do sistema',
      openThemeSettings: 'Abrir configurações de tema'
    },
    hints: {
      navigate: 'Navegar',
      select: 'Selecionar',
      close: 'Fechar'
    }
  },
  publicPortal: {
    nav: {
      quickstart: 'Início rápido',
      serviceStatus: 'Status do serviço',
      support: 'Suporte',
      terms: 'Termos do cliente',
      privacy: 'Política de privacidade',
      refundPolicy: 'Política de reembolso',
      tokushoho: 'Divulgação comercial (Japão)'
    },
    quickstart: {
      documentTitle: 'Guia de início rápido',
      eyebrow: 'Guia de integração',
      title: 'Dos preços de modelos à sua primeira requisição em streaming',
      subtitle: 'Siga estas seis etapas para consultar modelos e preços, adicionar saldo, criar uma chave de API, enviar uma requisição em streaming e conferir o uso com um Request ID rastreável.',
      primaryCtaAuthenticated: 'Abrir console',
      primaryCtaRegister: 'Criar conta',
      primaryCtaLogin: 'Entrar',
      secondaryCtaModels: 'Explorar catálogo de modelos',
      secondaryCtaDocs: 'Ler documentação',
      copyBaseUrl: 'Copiar Base URL',
      baseUrlCopied: 'Base URL copiada',
      firstRequestTitle: 'Primeira requisição em streaming',
      placeholdersHint: 'Espaços reservados: substitua YOUR_API_KEY pela sua chave do console e MODEL_ID por um modelo disponível no diretório. Nenhum modelo ou preço fictício é exibido.',
      stepsOutlineTitle: 'Etapas de integração',
      jumpToSnippet: 'Ir para o exemplo acima',
      endpointsSummary: 'Endpoints compatíveis: {openai} · {anthropic}',
      registrationDisabledBadge: 'Cadastro fechado',
      paymentDisabledBadge: 'Somente resgate',
      stepShort: {
        pricing: 'Modelos e preços',
        account: 'Conta',
        payment: 'Saldo e resgate',
        apiKey: 'Chave API',
        stream: 'Primeiro stream',
        usage: 'Uso e Request ID',
      },
      stepLabel: 'Etapa {step}',
      steps: {
        pricing: {
          title: '1. Consultar preços e diretório de modelos',
          description: 'Confira grupos disponíveis, modos de cobrança (token, requisição, imagem ou vídeo) e taxas antes de enviar tráfego.',
          actionModels: 'Abrir catálogo de modelos',
          actionLoginModels: 'Entrar para ver modelos',
          actionDocs: 'Abrir documentação',
          noteProtected: 'O acesso ao catálogo de modelos exige login nesta implantação.'
        },
        account: {
          title: '2. Criar conta ou entrar',
          description: 'Crie sua conta ou faça login para acessar chaves, pagamentos e registros de uso. Revise os acordos configurados antes de continuar.',
          actionRegister: 'Criar conta',
          actionLogin: 'Entrar',
          actionConsole: 'Ir ao painel',
          actionTerms: 'Termos do cliente',
          registrationClosedNote: 'O cadastro público está fechado nesta implantação; entre com uma conta existente.'
        },
        payment: {
          title: '3. Adicionar saldo ou ativar um plano',
          description: 'Recarregue seu saldo ou adquira um plano elegível usando os meios de pagamento configurados neste site.',
          actionPayment: 'Ir para pagamentos',
          actionRedeem: 'Resgatar código de saldo',
          actionOrders: 'Ver meus pedidos',
          noteRedeemOnly: 'O pagamento online não está habilitado nesta implantação. Use um código de resgate ou contate o suporte.'
        },
        apiKey: {
          title: '4. Criar uma chave de API',
          description: 'Gere uma chave de API no console e selecione o grupo que inclui o modelo desejado.',
          actionKeys: 'Criar chave de API',
          tip: 'Mantenha suas chaves de API em segredo no servidor ou ambiente local. Crie chaves separadas por aplicativo para controlar cotas e revogações.'
        },
        stream: {
          title: '5. Enviar sua primeira requisição em streaming',
          description: 'Aponte seu cliente compatível com OpenAI ou Anthropic para a URL base do gateway com stream ativado. Use -i no curl para ver o cabeçalho X-Client-Request-ID.',
          baseUrlLabel: 'URL base do gateway',
          copySnippet: 'Copiar exemplo',
          copied: 'Copiado',
          openaiTab: 'OpenAI Chat (Streaming)',
          anthropicTab: 'Anthropic Messages (Streaming)',
          curlNote: 'Substitua YOUR_API_KEY pela sua chave do console e MODEL_ID por um modelo disponível no catálogo.'
        },
        usage: {
          title: '6. Conferir uso e copiar seu Request ID',
          description: 'Abra Uso no console para verificar tokens, latência e valor cobrado. Copie o Request ID persistido em qualquer linha quando precisar de suporte.',
          actionUsage: 'Abrir registros de uso',
          actionKeyUsage: 'Consulta pública de chave',
          actionSupport: 'Precisa de ajuda? Contatar suporte',
          requestIdNote: 'Requisições HTTP padrão retornam X-Client-Request-ID no cabeçalho e salvam em Uso como client:<X-Client-Request-ID>. Turnos WebSocket ou tarefas assíncronas podem registrar um Request ID específico.'
        }
      },
      resourcesTitle: 'Recursos relacionados',
      resourcesSubtitle: 'Verifique a disponibilidade em tempo real do gateway, leia os termos configurados ou fale com o suporte informando um Request ID.'
    },
    status: {
      documentTitle: 'Status do serviço',
      eyebrow: 'Sonda de prontidão ao vivo',
      title: 'Status do serviço',
      subtitle: 'Disponibilidade ao vivo via /ingress-ready (HA) ou /api/v1/status (nó de entrada). Itens não observados estão listados abaixo.',
      refresh: 'Verificar agora',
      openExternalMonitor: 'Abrir monitor de status ao vivo',
      checking: 'Verificando...',
      probeTarget: 'Endpoint verificado',
      httpStatus: 'Status HTTP',
      latency: 'Latência da sonda',
      lastChecked: 'Última verificação',
      notAvailable: 'N/D',
      scopeBadges: {
        haIngress: 'HA Edge Ingress',
        nodeStatus: 'Somente nó de entrada'
      },
      states: {
        checking: {
          badge: 'Verificando',
          title: 'Verificando prontidão ao vivo...',
          description: 'Consultando /ingress-ready primeiro e recorrendo a /api/v1/status em implantações standalone.'
        },
        ready: {
          badge: 'Pronto'
        },
        readyIngress: {
          title: 'O ingress HA está pronto',
          description: 'A borda HA retornou HTTP 200 ("ready") em /ingress-ready, cobrindo Admin, inferência padrão e Responses.'
        },
        readyNode: {
          title: 'O nó de entrada está pronto',
          description: 'O nó respondeu HTTP 200 ("ready") em /api/v1/status (verifica apenas as dependências deste nó).'
        },
        notReady: {
          badge: 'Indisponível'
        },
        notReadyIngress: {
          title: 'O ingress HA informou indisponibilidade',
          description: 'A borda HA retornou HTTP 503 ("unavailable") em /ingress-ready.'
        },
        notReadyNode: {
          title: 'O nó de entrada não está pronto',
          description: '/api/v1/status retornou HTTP 503 ("not_ready"). Dependências, manutenção ou drenagem podem estar ativos.'
        },
        unobserved: {
          badge: 'Não observado',
          title: 'Sinal de prontidão não observável publicamente',
          description: 'Nem /ingress-ready nem /api/v1/status retornou um contrato reconhecido (último HTTP {status}).'
        },
        timeout: {
          badge: 'Tempo esgotado',
          title: 'Tempo esgotado na verificação de prontidão',
          description: 'O navegador não recebeu resposta a tempo de /ingress-ready ou /api/v1/status. Verifique sua rede ou tente novamente.',
        },
        unreachable: {
          badge: 'Inacessível',
          title: 'Não foi possível alcançar os endpoints de status',
          description: 'A requisição do navegador falhou ou expirou (falha de rede, proxy ou indisponibilidade).'
        }
      },
      fallbackTrace: '/ingress-ready verificado (HTTP {ingressStatus}), fallback para /api/v1/status',
      fallbackTraceError: '/ingress-ready inacessível, fallback para /api/v1/status',
      probeBreakdownTitle: 'Detalhes das sondas em tempo real',
      probeRows: {
        haIngressName: 'Prontidão do ingresso HA',
        nodeStatusName: 'Status do nó de entrada atual',
        notConfiguredFallback: 'Não configurado (HTTP {status}), fallback para nó',
        skippedCovered: 'Coberto pelo ingresso HA',
        timeout: 'Tempo esgotado',
        failed: 'Falha de conexão',
        unexpected: 'Resposta inesperada (HTTP {status})',
      },
      notObservedTag: 'Não observado',
      monitorAuthNote: 'É necessário fazer login para abrir o Monitor de canais',
      nextStepsTitle: 'Links relacionados',
      scopeTitle: 'Cobertura observada vs. não observada',
      observedTitle: 'Observado neste momento',
      observedItems: {
        haIngress: 'Ingress HA (/ingress-ready): verificação sem cache cobrindo Admin, inferência padrão e Responses.',
        nodeStatus: 'Status do nó (/api/v1/status): verificação sem cache de banco de dados, Redis e manutenção apenas do nó atual.'
      },
      unobservedTitle: 'Não observado nesta página',
      unobservedItems: {
        history: 'Percentuais históricos de uptime, SLA e linha do tempo de incidentes não são registrados nem exibidos aqui.',
        upstreams: 'A saúde individual de modelos ou provedores de IA externos não é medida aqui.',
        regions: 'Latência multirregião e limites por conta não são observados aqui.'
      },
      channelMonitorCta: 'Abrir monitor de canais',
      supportCta: 'Relatar um problema com Request ID',
      quickstartCta: 'Voltar ao início rápido'
    },
    support: {
      documentTitle: 'Suporte',
      eyebrow: 'Suporte ao cliente',
      title: 'Obter ajuda e compartilhar um Request ID',
      subtitle: 'Informe preferencialmente o Request ID copiado da página de Uso; se a chamada falhou antes do registro, envie X-Request-ID e X-Client-Request-ID.',
      contactTitle: 'Contato de suporte configurado',
      contactConfiguredHint: 'Fornecido pela configuração pública do operador deste site.',
      contactEmptyTitle: 'Nenhum contato público de suporte configurado ainda',
      contactEmptyDescription: 'O administrador ainda não publicou um contato público (contact_info). Verifique os anúncios do console ou fale com o administrador.',
      copyContact: 'Copiar contato',
      copied: 'Copiado',
      requestIdTitle: 'Como encontrar e copiar seu Request ID',
      requestIdSteps: {
        fromUsageTitle: 'Opção 1 — Copiar na página de Uso (Preferencial)',
        fromUsageBody: 'Faça login, abra Uso e clique em copiar na coluna Request ID (chamadas HTTP padrão ficam salvas como client:<X-Client-Request-ID>).',
        fromHeaderTitle: 'Opção 2 — Em caso de falha, informe X-Request-ID e X-Client-Request-ID',
        fromHeaderBody: 'Se a requisição falhar antes de aparecer em Uso, envie ambos os cabeçalhos HTTP X-Request-ID e X-Client-Request-ID.'
      },
      openUsageCta: 'Abrir página de Uso',
      openKeyUsageCta: 'Consulta pública de chave',
      openStatusCta: 'Ver status do serviço',
      helperTitle: 'Formatador de detalhes para suporte',
      helperDescription: 'Cole o Request ID de Uso (ou X-Request-ID e X-Client-Request-ID em falhas), modelo e breve descrição.',
      requestIdInputLabel: 'Request ID de Uso (ou X-Client-Request-ID / X-Request-ID)',
      requestIdInputPlaceholder: 'ex.: client:550e8400-e29b-41d4-a716-446655440000',
      modelInputLabel: 'Modelo (opcional)',
      modelInputPlaceholder: 'ex.: gpt-4o / claude-sonnet-4-5',
      issueInputLabel: 'O que aconteceu? (opcional)',
      issueInputPlaceholder: 'Código HTTP, X-Request-ID (se falhou), erro ou interrupção',
      copySummary: 'Copiar resumo de suporte',
      summaryCopied: 'Resumo copiado',
      channelsLabel: 'Canais de contato disponíveis',
      operatorNoteLabel: 'Nota do operador',
      openLink: 'Abrir link',
      sendEmail: 'Enviar e-mail',
      selfServiceTitle: 'Ferramentas de autoatendimento',
      openDocsCta: 'Abrir documentação',
      openHelpCenterCta: 'Central de ajuda',
      copyValue: 'Copiar',
      timeInputLabel: 'Horário do ocorrido (opcional)',
      timeInputPlaceholder: 'ex.: 2026-12-01 14:30 UTC-3',
      fillCurrentTime: 'Usar agora',
      clearForm: 'Limpar',
      copyFailed: 'Falha ao copiar — selecione e copie o texto manualmente',
      copyOnlyNote: 'Esta ferramenta apenas formata um resumo para copiar; ela não abre chamados nem envia mensagens automaticamente.',
      summaryPreviewLabel: 'Prévia do resumo'
    },
    terms: {
      documentTitle: 'Termos e acordos do cliente',
      eyebrow: 'Políticas e acordos',
      title: 'Termos de Serviço',
      subtitle: 'Termos legais vinculativos que regem seu acesso e uso do {siteName}, incluindo regras de uso, cobrança, retenção zero de dados, isenções de responsabilidade e penalidades.',
      updatedAt: 'Última atualização: {date}',
      openDocument: 'Ler documento',
      availableDocumentsTitle: 'Documentos de acordo completos',
      summaryTitle: 'Acordo vinculativo mediante cadastro ou uso da API',
      summaryBody: 'Ao criar uma conta, fazer login, adquirir créditos pré-pagos ou assinaturas, ou chamar qualquer endpoint de API do {siteName}, você concorda em ficar legalmente vinculado a estes Termos de Serviço, juntamente com nossa Política de Privacidade e Retenção Zero de Dados e nossa Política de Reembolso.',
      sections: {
        serviceAccount: {
          title: '1. Escopo do serviço e segurança da conta',
          body: 'O {siteName} opera um gateway comercial de API de IA com compatibilidade multiprotocolo, medição em tempo real e controles de acesso:',
          itemEligibility: 'Você deve ter pelo menos 18 anos (ou a maioridade legal em sua jurisdição) e possuir autorização válida para vincular sua empresa caso atue em nome de uma pessoa jurídica.',
          itemSecurity: 'Você é o único responsável por proteger suas credenciais de acesso, a autenticação em dois fatores (TOTP/Passkeys) e todas as chaves de API emitidas em sua conta, devendo revogar imediatamente qualquer chave comprometida.'
        },
        usageRules: {
          title: '2. Regras de uso do produto e condutas proibidas',
          body: 'Todo o tráfego de API roteado pelo {siteName} deve permanecer estritamente lícito, seguro e em conformidade:',
          itemLawful: 'Utilize o serviço apenas para fins comerciais, de pesquisa ou de desenvolvimento de software lícitos, em conformidade com todas as leis locais e internacionais aplicáveis e regras de controle de exportação.',
          itemNoAbuse: 'É estritamente proibido gerar, distribuir ou facilitar conteúdo ilegal, CSAM, violência extrema, terrorismo, malware, phishing, fraude, violação de privacidade ou infração de propriedade intelectual.',
          itemNoBypass: 'Nunca contorne limites de taxa, concorrência, tetos de gastos, cotas ou medição de faturamento; não crie múltiplas contas para abusar de créditos de teste, não realize ataques DDoS nem testes de invasão não autorizados, não faça engenharia reversa do gateway e não revenda credenciais de forma abusiva.',
          itemUpstream: 'Todas as solicitações de API também devem cumprir as políticas de uso aceitável e diretrizes de segurança dos provedores de modelos de IA subjacentes.'
        },
        billingRefunds: {
          title: '3. Cobrança, créditos pré-pagos e reembolsos',
          body: 'O {siteName} oferece medição transparente em tempo real e faturamento previsível para todos os modelos publicados:',
          itemPricing: 'As tarifas por milhão de tokens (entrada, saída e cache) e por solicitação são publicadas abertamente e debitadas automaticamente à medida que as chamadas são concluídas.',
          itemPayment: 'Os pagamentos online são processados com segurança por provedores compatíveis com PCI ou por um Merchant of Record autorizado; os tributos aplicáveis são informados no checkout e recibos eletrônicos de pagamento (Payment Receipts) ficam disponíveis no painel.',
          itemRefunds: 'A elegibilidade de reembolso para saldos pré-pagos não utilizados e cobranças duplicadas é regida exclusivamente pela nossa Política de Reembolso. Créditos consumidos, bônus promocionais e valores ligados a violações não são reembolsáveis.',
          refundPolicyCta: 'Ler a Política de Reembolso completa'
        },
        privacyZdr: {
          title: '4. Privacidade de dados e retenção zero de dados (ZDR)',
          body: 'O {siteName} é arquitetado como um gateway de API pass-through focado em privacidade:',
          itemZeroRetention: 'Prompts de API, instruções de sistema, chamadas de ferramentas e respostas geradas transitam apenas em memória, nunca são armazenados em logs persistentes e nunca são usados para treinar modelos de IA.',
          itemMetadata: 'Registramos apenas metadados operacionais e de faturamento mínimos sem conteúdo (data/hora, modelo, contagem de tokens, custo em USD, status HTTP, ID de solicitação e telemetria transitória de segurança), com exportação e exclusão de dados por autoatendimento (GDPR/LGPD) no seu Perfil.',
          privacyPolicyCta: 'Ler a Política de Privacidade e ZDR completa'
        },
        disclaimers: {
          title: '5. Disponibilidade do serviço, isenções e limitação de responsabilidade',
          body: 'Revise os limites operacionais, isenções de garantia e tetos de responsabilidade aplicáveis ao {siteName}:',
          itemAsIs: 'A plataforma e todos os endpoints de API são fornecidos estritamente “COMO ESTÃO” (AS IS) e “CONFORME DISPONÍVEL” (AS AVAILABLE), sem garantias expressas, implícitas ou legais de comercialização, adequação a uma finalidade específica, não violação ou operação ininterrupta.',
          itemAiOutput: 'Modelos de IA são probabilísticos e podem produzir resultados imprecisos ou indesejados. Não garantimos a precisão, legalidade ou adequação de conteúdos gerados por IA; você deve verificar os resultados de forma independente antes de utilizá-los em produção ou em contextos médicos, jurídicos ou financeiros.',
          itemUpstreamOutage: 'Não nos responsabilizamos por atrasos, limitações de taxa, descontinuação de modelos, indisponibilidade de provedores subjacentes, manutenções programadas, falhas de rede ou eventos de força maior fora do nosso controle razoável.',
          itemLiabilityCap: 'Na extensão máxima permitida por lei, excluímos danos indiretos, incidentais, consequenciais ou lucros cessantes, e nossa responsabilidade total acumulada não excederá os valores efetivamente pagos por você nos 12 meses anteriores ao evento que originou a reclamação (ou USD 100 caso nenhum valor tenha sido pago), ou o mínimo permitido por lei.'
        },
        userBreach: {
          title: '6. Violação pelo usuário, medidas corretivas e indenização',
          body: 'Para proteger a integridade da plataforma e a conformidade de pagamentos, o {siteName} aplica medidas rigorosas contra violações:',
          itemEnforcement: 'Ao detectar ou suspeitar razoavelmente de violações destes Termos, abuso, atividade ilícita ou fraude de pagamento, poderemos imediatamente limitar o tráfego, revogar chaves de API, congelar saldos sob análise ou suspender/encerrar sua conta sem aviso prévio e sem reembolso dos valores vinculados à violação.',
          itemChargeback: 'Iniciar uma contestação de pagamento ou chargeback não autorizado ou de má-fé após consumir créditos de API constitui violação grave e acarreta suspensão imediata da conta, revogação das chaves, estorno dos créditos e envio de logs de uso e recibos às redes de pagamento.',
          itemAccountability: 'Você assume integral responsabilidade legal e financeira por todas as solicitações de API, conteúdos, aplicações integradas e custos gerados por meio da sua conta e das suas chaves de API.',
          itemIndemnification: 'Você concorda em defender, indenizar e isentar a plataforma, seus operadores e afiliados de quaisquer reclamações de terceiros, multas regulatórias, penalidades de provedores subjacentes, danos e honorários advocatícios razoáveis decorrentes da sua violação, uso ilícito ou infração.'
        },
        ipChanges: {
          title: '7. Propriedade intelectual, alterações e resolução de disputas',
          body: 'Os direitos de propriedade, atualizações contratuais e resolução de disputas no {siteName} funcionam da seguinte forma:',
          itemOwnership: 'Você retém todos os direitos sobre seus prompts de entrada e resultados gerados na medida permitida pela lei e pelos termos dos provedores subjacentes; o software, a interface, as marcas e a documentação da plataforma permanecem propriedade exclusiva dela e de seus licenciantes.',
          itemModifications: 'Forneceremos aviso prévio sobre alterações relevantes por meio de aviso no site, e-mail ou data de vigência atualizada; o uso contínuo após a vigência constitui aceitação.',
          itemDisputes: 'As partes buscarão primeiro uma solução amigável de boa-fé por meio dos canais oficiais de suporte antes de procedimentos formais sob a legislação aplicável na jurisdição do operador.'
        }
      },
      contactNoteTitle: 'Dúvidas sobre termos ou cobrança?',
      contactNoteEmpty: 'As informações públicas de contato do operador ainda não foram configuradas.',
      corePoliciesTitle: 'Políticas de privacidade e reembolso',
      privacyCardHint: 'Retenção zero de dados para prompts e respostas',
      refundCardHint: 'Elegibilidade e fluxo de autoatendimento para créditos não utilizados',
      backToQuickstart: 'Guia de início rápido',
      goToSupport: 'Suporte',
      goToLogin: 'Entrar'
    },
    privacy: {
      documentTitle: 'Política de privacidade e retenção zero de dados',
      eyebrow: 'Privacidade e dados',
      title: 'Política de privacidade e retenção zero de dados',
      subtitle: 'Como o {siteName} trata tráfego de API, metadados de faturamento e informações de conta com retenção zero rigorosa para dados de inferência.',
      zdrHighlightTitle: 'Retenção zero de dados para prompts e respostas da API',
      zdrHighlightBody: 'O {siteName} não armazena seus prompts de API, instruções de sistema nem respostas dos modelos em logs persistentes, e nunca usa dados de clientes para treinar modelos de IA.',
      sections: {
        noStorage: {
          title: '1. O que não armazenamos nem usamos para treinamento',
          body: 'O {siteName} opera como um gateway de API pass-through focado na privacidade do desenvolvedor:',
          itemPrompts: 'Prompts, mensagens de chat, chamadas de ferramentas e respostas geradas transitam apenas em memória e são descartados imediatamente após a entrega.',
          itemTraining: 'Dados de inferência de clientes nunca são retidos para treinamento, ajuste fino ou criação de conjuntos de dados.',
          itemTransit: 'Todo o tráfego de API entre sua aplicação, nosso gateway e os provedores de modelos é criptografado em trânsito via TLS.'
        },
        metadataLogged: {
          title: '2. Metadados operacionais e de faturamento registrados',
          body: 'Para garantir cobrança precisa, controle de limites e diagnóstico, registramos apenas metadados mínimos sem conteúdo:',
          itemUsage: 'Data/hora da solicitação, ID do modelo, referência da chave de API, contagem de tokens (entrada/saída/cache) e custo cobrado em USD.',
          itemDiagnostics: 'Código de status HTTP, latência e Request ID rastreável (X-Client-Request-ID / X-Request-ID) para investigações de suporte.',
          itemSecurity: 'Telemetria transitória de IP e prevenção a abusos necessária para proteger a disponibilidade e aplicar ACLs configuradas.'
        },
        accountBilling: {
          title: '3. Informações de conta, faturamento e pagamento',
          body: 'Ao criar uma conta ou adicionar saldo no {siteName}, armazenamos apenas o necessário para operar seu espaço de trabalho:',
          itemProfile: 'E-mail da conta, vínculos de autenticação, perfil de cobrança opcional (nome/empresa, endereço, país, CPF/CNPJ/VAT) usado apenas nos recibos de pagamento e histórico de pedidos.',
          itemProcessors: 'Números de cartão e credenciais sensíveis são processados diretamente por provedores compatíveis com PCI (como Stripe ou Airwallex) e nunca são salvos em nossos servidores.'
        },
        upstreamSecurity: {
          title: '4. Provedores de IA e controles de segurança',
          body: 'Solicitações roteadas pelo {siteName} são encaminhadas a endpoints comerciais de API de IA. Proteja sua conta com chaves de API limitadas, tetos de gasto, 2FA (TOTP) e Passkeys.'
        },
        cookies: {
          title: '5. Apenas cookies essenciais',
          body: 'O {siteName} usa apenas cookies e armazenamento local estritamente necessários para autenticação, segurança, tema e idioma. Não usamos rastreadores publicitários de terceiros.'
        },
        dataRights: {
          title: '6. Seus controles e direitos GDPR em autoatendimento',
          body: 'Você pode atualizar ou limpar seu perfil de cobrança no Perfil, revogar chaves de API imediatamente ou contatar o suporte do {siteName} para dúvidas de privacidade.',
          gdprSelfService: 'De acordo com o GDPR e leis aplicáveis, você pode exportar uma cópia JSON dos seus dados de conta ou excluir sua conta permanentemente diretamente no Perfil.',
          managePrivacyCta: 'Abrir controles de privacidade no Perfil'
        }
      },
      contactTitle: 'Dúvidas sobre privacidade e proteção de dados',
      discordSupport: 'Suporte no Discord'
    },
    refundPolicy: {
      documentTitle: 'Política de reembolso',
      eyebrow: 'Faturamento e reembolsos',
      title: 'Política de reembolso',
      subtitle: 'Regras claras e transparentes sobre reembolso de créditos não utilizados, solicitações em autoatendimento e prazos no {siteName}.',
      summaryTitle: 'Reembolsos justos para créditos pré-pagos não utilizados',
      summaryBody: 'Créditos pré-pagos não utilizados no {siteName} são elegíveis para reembolso no método de pagamento original em canais compatíveis, com cotação instantânea na página Meus pedidos.',
      sections: {
        eligibility: {
          title: '1. Cenários elegíveis para reembolso',
          body: 'Você pode solicitar reembolso nas seguintes situações:',
          itemUnused: 'Créditos pré-pagos não utilizados de pedidos de recarga concluídos via métodos elegíveis (como Stripe).',
          itemDuplicate: 'Cobranças duplicadas acidentais ou divergências de cobrança verificadas.',
          itemPartial: 'Reembolsos parciais são suportados quando apenas parte da recarga foi usada — a cotação reflete automaticamente seu saldo restante.'
        },
        exclusions: {
          title: '2. Itens não reembolsáveis',
          itemConsumed: 'Créditos de API já consumidos por solicitações de modelos e uso de tokens.',
          itemBonus: 'Créditos promocionais, bônus de recarga, reembolsos de indicação e códigos/cupons resgatados.',
          itemAbuse: 'Saldos de contas suspensas por fraude, abuso de chargeback ou violação dos Termos do cliente.'
        },
        selfService: {
          title: '3. Fluxo de reembolso em autoatendimento',
          body: 'Pedidos de saldo elegíveis podem ser reembolsados diretamente pelo console:',
          step1: 'Faça login e abra Meus pedidos no painel.',
          step2: 'Clique em Solicitar reembolso em um pedido elegível concluído para visualizar a cotação instantânea.',
          step3: 'Informe um breve motivo e confirme. O saldo não utilizado será deduzido e o reembolso será enviado ao método de pagamento original.'
        },
        processing: {
          title: '4. Prazos de processamento e métodos de pagamento',
          body: 'Reembolsos aprovados por cartão/Stripe são iniciados imediatamente e normalmente aparecem na fatura em 5 a 10 dias úteis, conforme o banco emissor. Pagamentos via criptomoeda (USDT) ou manuais podem exigir verificação do suporte.'
        },
        disputes: {
          title: '5. Dúvidas e contestações de cobrança',
          body: 'Se notar uma cobrança inesperada ou precisar de ajuda com um pedido no {siteName}, entre em contato com o suporte ou abra um ticket antes de iniciar um chargeback bancário.'
        }
      },
      openOrdersCta: 'Ir para Meus pedidos',
      contactTitle: 'Suporte de faturamento e reembolsos'
    },
    tokushoho: {
      documentTitle: 'Divulgação Comercial Legal (Japão)',
      eyebrow: 'Aviso legal (Japão)',
      title: '特定商取引法に基づく表記',
      subtitle: 'Divulgação comercial estatutária para clientes no Japão que utilizam o {siteName}.',
      fields: {
        seller: 'Operador comercial',
        serviceName: 'Nome do serviço',
        address: 'Endereço comercial',
        contact: 'Contato / Suporte',
        price: 'Preços',
        priceValue: 'Exibidos por modelo e plano em USD na Praça de modelos e na página de recarga',
        additionalFees: 'Taxas adicionais',
        additionalFeesValue: 'Custos de conexão à Internet são de responsabilidade do cliente; eventuais taxas de pagamento são mostradas antes da finalização.',
        paymentMethods: 'Métodos de pagamento',
        paymentMethodsValue: 'Cartões de crédito/débito (Stripe, incluindo Apple Pay / Google Pay / JCB quando habilitados) e outros métodos exibidos no checkout.',
        paymentTiming: 'Momento do pagamento',
        paymentTimingValue: 'Pré-pago no momento da recarga ou assinatura; a recarga automática cobra quando o saldo fica abaixo do limite configurado.',
        deliveryTiming: 'Entrega do serviço',
        deliveryTimingValue: 'Créditos de API e assinaturas são liberados imediatamente após a confirmação do pagamento.',
        returns: 'Cancelamentos e reembolsos',
        returnsValue: 'Créditos pré-pagos não utilizados podem ser reembolsados conforme nossa Política de reembolso.',
        disclosedUponRequest: 'Informado prontamente mediante solicitação via e-mail de suporte.',
        contactViaSupport: 'Entre em contato conosco pela página de Suporte.'
      }
    }
  },
  blog: {
    title: 'Blog',
    description: 'Novidades do produto, notas de engenharia de IA, comparativos e guias de integração da nossa equipe.',
    readMore: 'Ler artigo',
    publishedAt: 'Publicado em {date}',
    backToList: 'Voltar para o blog',
    onThisPage: 'Nesta página',
    emptyTitle: 'Nenhum artigo publicado ainda',
    emptyDescription: 'Os artigos publicados aparecerão aqui assim que estiverem prontos.',
    emptyPageTitle: 'Nenhum artigo nesta página',
    backToFirstPage: 'Ir para a primeira página',
    notFoundTitle: 'Artigo não encontrado',
    notFoundDescription: 'Esta publicação pode ter sido retirada, movida ou removida.',
    unavailableTitle: 'Blog indisponível',
    unavailableDescription: 'O modo atual do site restringe o acesso público aos artigos do blog.',
    loadFailedTitle: 'Não foi possível carregar o blog',
    loadFailedDescription: 'Verifique sua conexão e tente novamente.',
    retry: 'Tentar novamente',
    prevPage: 'Anterior',
    nextPage: 'Próxima',
    pageOf: 'Página {page} de {total}',
    totalPosts: '{count} artigo | {count} artigos',
    translation: {
      title: 'Traduções do artigo',
      hint: 'O Bilibili Index-Translate traduz título, resumo e texto em Markdown em segundo plano e cria um link para cada idioma. As traduções ficam públicas quando o original é publicado.',
      source: 'Idioma original',
      queue: 'Traduzir seleção',
      selectAll: 'Selecionar todos',
      selectNone: 'Limpar seleção',
      missing: 'Sem tradução',
      queued: 'Na fila',
      running: 'Traduzindo',
      ready: 'Pronto para publicar',
      live: 'Publicado',
      stale: 'Original atualizado',
      failed: 'Falha na tradução',
      retrying: 'Aguardando nova tentativa',
      open: 'Ler tradução',
      statusFailed: 'Não foi possível carregar o status da tradução.',
      queuedToast: 'Solicitação enviada. Você pode fechar o editor.',
    },
    editorial: {
      mastheadLabel: 'O blog',
      mastheadHeadline: 'Notas e lançamentos.',
      latestLabel: 'Mais recente',
      subscribeRss: 'Assinar via RSS',
      rssFeed: 'Feed RSS',
      coverStory: 'Destaque',
      readStory: 'Ler a matéria',
      moreStories: 'Mais artigos',
      publishedLabel: 'Publicado',
      readingLabel: 'Leitura',
      readingMinutes: '{minutes} min',
      copyLink: 'Copiar link',
      copiedLink: 'Copiado',
      allPosts: 'Todos os artigos',
      keepReading: 'Continue lendo',
      backPagesDocsLabel: 'Documentação',
      backPagesDocsTitle: 'Guias, referência da API e notas de configuração para construir com {siteName}.',
      backPagesDocsAction: 'Explorar documentação',
      backPagesSupportLabel: 'Suporte',
      backPagesSupportTitle: 'Dúvidas, status do serviço e suporte direto para equipes que usam {siteName}.',
      backPagesSupportAction: 'Acessar suporte',
      backPagesSubscribeLabel: 'Assinar',
      backPagesSubscribeBody: 'Novos artigos no seu leitor assim que publicados. Sem conta nem lista de e-mails.',
      backPagesQuickstartPrompt: 'Novo no {siteName}?',
      backPagesQuickstartAction: 'Ler o início rápido'
    }
  },
  profile: {
    balanceNotify: {
      webhookUrl: 'URL de alerta Webhook (Discord / Slack / JSON personalizado)',
      webhookUrlHint: 'Endpoint HTTPS público opcional que recebe alertas JSON compatíveis com Discord/Slack quando seu saldo ficar abaixo do limite. Deixe vazio para desativar.',
      webhookUrlPlaceholder: 'https://discord.com/api/webhooks/... ou https://hooks.slack.com/services/...',
      webhookUrlInvalid: 'Informe uma URL de webhook http:// ou https:// válida.',
      webhookUrlTooLong: 'A URL do webhook deve ter no máximo 500 caracteres.',
      webhookSaved: 'URL de alerta Webhook salva',
      webhookCleared: 'URL de alerta Webhook removida',
      webhookTestButton: 'Enviar alerta de teste',
      webhookTesting: 'Enviando...',
      webhookTestSuccess: 'Alerta Webhook de teste entregue com sucesso',
      webhookTestFailed: 'Falha ao entregar o alerta Webhook de teste'
    },
    gdpr: {
      title: 'Privacidade e controle de dados (GDPR)',
      description: 'Baixe uma cópia JSON portável dos dados da sua conta ou exclua sua conta permanentemente.',
      exportTitle: 'Exportar meus dados da conta',
      exportDescription: 'Baixa um arquivo JSON contendo perfil, dados de cobrança, identidades vinculadas, metadados mascarados de chaves de API, pedidos e equipes (sem senhas ou segredos).',
      exportButton: 'Exportar meus dados (JSON)',
      exporting: 'Exportando...',
      exportSuccess: 'Exportação dos dados baixada',
      deleteTitle: 'Excluir conta',
      deleteDescription: 'Desativa permanentemente sua conta, revoga todas as chaves de API e desconecta métodos de pagamento salvos. Esta ação não pode ser desfeita.',
      deleteButton: 'Excluir conta',
      deleteModalTitle: 'Excluir sua conta permanentemente',
      deleteWarning: 'Todas as suas chaves de API serão revogadas imediatamente, o cartão de recarga automática será removido e sua conta será desativada permanentemente.',
      confirmEmailLabel: 'Digite o e-mail da sua conta para confirmar',
      confirmEmailPlaceholder: 'Digite seu endereço de e-mail exato',
      passwordLabel: 'Senha atual (opcional para contas somente OAuth)',
      passwordPlaceholder: 'Digite sua senha atual',
      confirmDeleteButton: 'Confirmar exclusão da conta',
      deleting: 'Excluindo...',
      deleteSuccess: 'Sua conta foi excluída',
      adminForbidden: 'Contas de administrador não podem ser autoexcluídas.',
      teamOwnershipActive: 'Exclua ou transfira equipes com outros membros ativos antes de excluir sua conta.',
      emailMismatch: 'O e-mail informado não corresponde ao da sua conta.'
    },
    trialCredit: {
      claimableTitle: 'Crédito de teste gratuito disponível',
      claimableDescription: 'Vincule {providers} abaixo para receber automaticamente até ${amount} USD em crédito de teste gratuito.',
      claimedBadge: 'Crédito de teste resgatado',
      claimedDescription: 'Você resgatou ${amount} USD em créditos de teste nesta conta.',
      allowedGroupsHint: 'O crédito de teste só pode ser usado nos grupos designados: {groups}.'
    }
  },
  teams: {
    title: 'Espaços de Equipe',
    subtitle: 'Compartilhe um único saldo USD com limites de gasto por membro e rastreamento transparente de uso.',
    createTeam: 'Criar equipe',
    createModalTitle: 'Criar espaço de equipe',
    createSuccess: 'Espaço de equipe criado',
    teamName: 'Nome da equipe',
    teamNamePlaceholder: 'ex.: Acme AI Engineering',
    monthlyBudget: 'Orçamento mensal da equipe (USD)',
    monthlyBudgetHint: 'Meta mensal opcional em USD (0 = ilimitado).',
    unlimited: 'Ilimitado',
    sharedBalance: 'Saldo compartilhado',
    membersCount: '{count} membros',
    empty: {
      title: 'Colabore com um saldo USD compartilhado',
      description: 'Crie um espaço de equipe leve para emitir chaves de API com saldo centralizado, limites individuais e análise de economia por membro.',
      featurePool: 'Um saldo USD compartilhado cobrado diretamente da conta do proprietário',
      featureCaps: 'Limites de gasto USD por membro aplicados automaticamente em cada chave',
      featureUsage: 'Requisições, tokens, custo faturado e economia vs preço oficial por membro',
      cta: 'Criar sua primeira equipe'
    },
    roles: {
      owner: 'Proprietário',
      admin: 'Admin',
      member: 'Membro'
    },
    tabs: {
      members: 'Membros e convites',
      keys: 'Chaves de API da equipe',
      usage: 'Uso e economia'
    },
    settings: {
      button: 'Configurações da equipe',
      title: 'Configurações da equipe',
      saveSuccess: 'Configurações da equipe atualizadas',
      dangerTitle: 'Zona de perigo',
      dangerDesc: 'Excluir esta equipe revoga permanentemente todas as chaves de API e convites pendentes. O histórico de uso é preservado.',
      deleteButton: 'Excluir equipe',
      deleteConfirm: 'Tem certeza que deseja excluir "{name}"? Todas as chaves da equipe serão revogadas.',
      deleteSuccess: 'Equipe excluída'
    },
    members: {
      title: 'Membros da equipe',
      member: 'Membro',
      role: 'Função',
      budgetLimit: 'Limite de gasto (USD)',
      joinedAt: 'Entrou em',
      actions: 'Ações',
      editBudget: 'Editar membro',
      updateSuccess: 'Membro atualizado',
      remove: 'Remover',
      removeConfirm: 'Remover {name} desta equipe? As chaves de API dele serão revogadas.',
      removeSuccess: 'Membro removido da equipe',
      leave: 'Sair da equipe',
      leaveConfirm: 'Sair de "{name}"? Suas chaves de API desta equipe serão revogadas.',
      leaveSuccess: 'Você saiu da equipe',
      you: 'Você'
    },
    invites: {
      title: 'Convidar membro',
      email: 'E-mail do membro',
      emailPlaceholder: "teammate{'@'}company.com",
      role: 'Função',
      budgetLimit: 'Limite do membro (USD)',
      budgetLimitHint: '0 = ilimitado dentro do saldo da equipe',
      send: 'Criar link de convite',
      createdSuccess: 'Convite criado — copie e compartilhe o link',
      pendingTitle: 'Convites pendentes',
      empty: 'Nenhum convite pendente.',
      expiresAt: 'Expira em {date}',
      copyLink: 'Copiar link',
      linkCopied: 'Link de convite copiado',
      revoke: 'Revogar',
      revokedSuccess: 'Convite revogado'
    },
    keys: {
      title: 'Chaves de API da equipe',
      description: 'As chaves da equipe consomem o saldo compartilhado respeitando o limite USD de cada membro.',
      create: 'Criar chave da equipe',
      createModalTitle: 'Criar chave de API da equipe',
      name: 'Nome da chave',
      namePlaceholder: 'ex.: Claude Code - Frontend',
      group: 'Grupo de modelos',
      groupPlaceholder: 'Selecionar grupo (opcional)',
      member: 'Atribuir ao membro',
      quota: 'Limite da chave (USD)',
      quotaHint: '0 = ilimitado (até o limite do membro atribuído).',
      quotaExceedsMemberCap: 'O limite da chave não pode exceder o limite do membro (${limit}).',
      keyColumn: 'Chave de API',
      ownerColumn: 'Membro',
      spendColumn: 'Gasto / Limite',
      statusColumn: 'Status',
      empty: 'Nenhuma chave de API da equipe criada ainda.',
      copyKey: 'Copiar chave',
      copied: 'Copiada',
      revoke: 'Revogar',
      revokeConfirm: 'Revogar a chave "{name}"? Requisições com ela falharão imediatamente.',
      createdSuccess: 'Chave de API da equipe criada',
      revokedSuccess: 'Chave de API da equipe revogada'
    },
    usage: {
      title: 'Uso e economia por membro',
      description: 'Acompanhe gastos, tokens consumidos e economia vs preço oficial de cada membro.',
      member: 'Membro',
      requests: 'Requisições',
      tokens: 'Tokens',
      billedCost: 'Custo faturado',
      savedCost: 'Economia vs oficial',
      budgetUsage: 'Uso do orçamento',
      empty: 'Nenhum uso registrado para esta equipe ainda.',
      totalBilled: 'Total faturado',
      totalSaved: 'Total economizado',
      totalRequests: 'Total de requisições'
    },
    invitePage: {
      title: 'Convite de equipe',
      subtitle: 'Revise os detalhes abaixo para aceitar seu convite e entrar na equipe.',
      invitedTo: 'Convidado para o espaço',
      roleLabel: 'Função atribuída',
      budgetLabel: 'Seu limite de gasto',
      inviterLabel: 'Convidado por',
      invitedEmailLabel: 'E-mail convidado',
      expiresLabel: 'Expira em',
      acceptButton: 'Aceitar e entrar',
      accepting: 'Entrando...',
      acceptSuccess: 'Bem-vindo à {name}!',
      goToTeams: 'Ir para Equipes',
      invalidTitle: 'Convite indisponível',
      wrongEmailHint: 'Certifique-se de estar logado com o e-mail exato para o qual o convite foi enviado.',
      statusExpired: 'Este convite expirou.',
      statusRevoked: 'Este convite foi revogado.',
      statusAccepted: 'Este convite já foi aceito.'
    }
  },
  admin: {
    groups: {
      translationSettings: {
        title: 'Configurações do motor de tradução',
        description: 'Escolha o provedor de tradução (Bilibili Index-Translate ou API compatível com OpenAI) compartilhado entre Grupos, Blog e Documentação.'
      },
      batchTranslate: {
        button: 'Traduzir em lote',
        title: 'Tradução automática em lote de grupos',
        description: 'Preenche automaticamente traduções ausentes de nomes e descrições de grupos usando o provedor configurado.',
        targetLocales: 'Idiomas de destino',
        selectAll: 'Selecionar tudo',
        clearSelection: 'Limpar',
        overwriteLabel: 'Sobrescrever traduções existentes',
        overwriteHint: 'Desativado por padrão para manter traduções existentes e preencher apenas as ausentes.',
        start: 'Iniciar tradução em lote',
        running: 'Traduzindo...',
        progressCurrent: 'Traduzindo "{name}" ({current}/{total})...',
        summaryTitle: 'Resumo da tradução em lote',
        summaryTotal: '{total} grupo(s) processado(s)',
        statTranslated: 'Traduzidos',
        statSkipped: 'Ignorados',
        statFailed: 'Falhas',
        errorsTitle: 'Grupos com erro',
        completedSuccess: 'Tradução em lote concluída: {translated} traduzidos, {skipped} ignorados.',
        completedWithErrors: 'Tradução em lote concluída com erros: {translated} traduzidos, {skipped} ignorados, {failed} falhas.',
        failed: 'Falha na tradução em lote. Verifique as configurações do provedor e tente novamente.'
      }
    },
    channels: {
      form: {
        defaultPrices: 'Preços padrão (usados quando nenhuma faixa corresponde)'
      }
    },
    settings: {
      emailProvider: {
        label: 'Provedor de e-mail',
        smtp: 'SMTP',
        resend: 'Resend (HTTP API)',
        smtpHint: 'Envie e-mails por meio de um servidor SMTP padrão.',
        resendHint: 'Envie e-mails pela API HTTP do Resend sem abrir portas SMTP.'
      },
      resend: {
        title: 'Configurações do Resend',
        description: 'Configure a API HTTP do Resend para envio de e-mails transacionais',
        apiKey: 'Chave de API do Resend',
        apiKeyPlaceholder: 're_xxxxxxxxx',
        apiKeyConfiguredPlaceholder: 'Configurada (deixe em branco para manter)',
        apiKeyHint: 'Crie uma chave de API no painel do Resend:',
        apiKeyConfiguredHint: 'Chave de API configurada. Deixe em branco para manter o valor atual ou gerencie em',
        apiKeysLink: 'Resend API Keys',
        fromEmail: 'E-mail de remetente',
        fromEmailPlaceholder: "noreply{'@'}mail.yourdomain.com",
        fromEmailHint: "Use um endereço de domínio verificado (ex.: noreply{'@'}mail.yourdomain.com) ou onboarding{'@'}resend.dev para testes em sandbox.",
        fromName: 'Nome do remetente',
        fromNamePlaceholder: 'Sub2API',
        fromNameHint: 'Nome de exibição opcional mostrado aos destinatários.',
        replyTo: 'E-mail de resposta (Reply-To)',
        replyToPlaceholder: "support{'@'}yourdomain.com",
        replyToHint: 'Endereço opcional que recebe respostas aos e-mails do sistema.',
        connectionSuccess: 'Conexão com a API do Resend verificada',
        failedToTest: 'Falha ao verificar a conexão com a API do Resend',
        broadcastSectionTitle: 'Broadcasts e isolamento de subdomínio (Opcional)',
        broadcastSectionDescription: "Use um subdomínio dedicado (ex.: news{'@'}news.yourdomain.com) para broadcasts de clientes para que cancelamentos de inscrição ou rejeições nunca afetem e-mails transacionais de verificação ou redefinição de senha. Deixe em branco para reutilizar o e-mail de remetente acima.",
        openBroadcastsLink: 'Abrir broadcasts de clientes',
        broadcastFromEmail: 'E-mail remetente de broadcasts',
        broadcastFromEmailPlaceholder: "news{'@'}news.yourdomain.com",
        broadcastFromEmailHint: "Endereço opcional em subdomínio dedicado (ex.: news{'@'}news.yourdomain.com). Usa o e-mail de remetente acima se ficar vazio.",
        broadcastFromName: 'Nome remetente de broadcasts',
        broadcastFromNamePlaceholder: 'Novidades Sub2API',
        broadcastFromNameHint: 'Nome de exibição opcional para broadcasts. Usa o nome de remetente ou do site se ficar vazio.',
        broadcastReplyTo: 'Reply-To de broadcasts',
        broadcastReplyToPlaceholder: "hello{'@'}yourdomain.com",
        broadcastReplyToHint: 'Endereço opcional para respostas de broadcasts. Usa o Reply-To acima se ficar vazio.'
      },
      testEmail: {
        descriptionResend: 'Envie um e-mail de teste pelo Resend para validar a chave de API e o remetente'
      },
      payment: {
        providerWaffo: 'Waffo Pancake (MoR)',
        field_taxCategory: 'Categoria fiscal',
        field_environment: 'Ambiente',
        field_allowPromotionCodes: 'Permitir códigos promocionais',
        field_webhookPublicKey: 'Chave pública do Webhook',
        field_waffoMerchantIdHint: 'Merchant ID obtido no painel do Waffo (por exemplo, MER_xxx).',
        field_waffoStoreIdHint: 'Store ID obtido no painel do Waffo (por exemplo, STO_xxx).',
        field_waffoPrivateKeyHint: 'Chave privada RSA do comerciante (PEM ou Base64 PKCS#8/PKCS#1) usada para assinar requisições à API do Waffo. Deixe em branco ao editar para manter a chave salva.',
        field_waffoProductIdHint: 'Product ID opcional do Waffo (por exemplo, PROD_xxx). Deixe em branco para o backend criar ou reutilizar automaticamente um produto padrão com preço dinâmico.',
        field_waffoTaxCategoryHint: 'Categoria fiscal usada no cálculo global de impostos MoR do Waffo (padrão: saas).',
        field_waffoEnvironmentHint: 'Selecione auto para seguir a URL base da API do Waffo ou force o modo prod / test.',
        field_waffoAllowPromotionCodesHint: 'Define se os usuários podem inserir códigos promocionais do Waffo no checkout hospedado (padrão: false).',
        field_waffoWebhookPublicKeyHint: 'Chave pública RSA opcional do Waffo (PEM ou Base64) para verificar assinaturas de webhook. Deixe vazia para usar a chave pública integrada do ambiente ativo.',
        field_waffoApiBaseHint: 'URL base da API do Waffo Pancake. Padrão: https://api.waffo.ai.',
        waffoWebhookHint: 'Configure a URL abaixo como endpoint de Webhook no painel do Waffo para creditar pedidos concluídos automaticamente:',
        waffoGuideSummary: 'Aceite pagamentos globais pelo checkout hospedado do Waffo Pancake com gestão fiscal Merchant of Record (MoR).',
        waffoGuideStep1: 'Informe seu Merchant ID, Store ID e a chave privada RSA do painel do Waffo.',
        waffoGuideStep2: 'Adicione a URL de Webhook abaixo no painel do Waffo (e, opcionalmente, cole uma chave pública de Webhook personalizada).',
        waffoGuideStep3: 'Escolha o modo pop-up ou redirecionamento para o checkout hospedado; os pedidos são creditados ao receber o webhook verificado.',
        waffoGuideNote: 'O Waffo Pancake atua como Merchant of Record (MoR). Reembolsos automáticos via API ficam desabilitados aqui; processe reembolsos diretamente no painel do Waffo.',
        waffoRefundDisabledNote: 'Os reembolsos MoR do Waffo Pancake devem ser processados no painel do Waffo; os botões de reembolso automático estão desativados.',
      }
    },
    emailBroadcasts: {
      title: 'Broadcasts de e-mail',
      description: 'Sincronize segmentos de clientes e envie lançamentos de modelos, atualizações de produto e anúncios via Resend Broadcasts.',
      actions: {
        emailSettings: 'Configurações de e-mail',
        openResendDashboard: 'Abrir painel do Resend',
        refresh: 'Atualizar',
        newBroadcast: 'Novo broadcast',
      },
      status: {
        fromLabel: 'Remetente do broadcast',
        replyToLabel: 'Responder para',
        notConfigured: 'Não configurado',
        dedicatedDomainBadge: 'Remetente dedicado ativo',
        subdomainTipBadge: 'Dica de subdomínio',
        subdomainTipHint: "Usando o mesmo remetente dos e-mails transacionais. Configure um subdomínio dedicado (ex.: news{'@'}news.yourdomain.com) em Configurações de e-mail para proteger a entregabilidade.",
      },
      alerts: {
        notConfiguredTitle: 'Chave de API do Resend não configurada',
        notConfiguredDesc: 'Configure sua chave de API do Resend e um domínio verificado em Configurações de e-mail antes de sincronizar contatos ou enviar broadcasts.',
        goToSettings: 'Ir para configurações de e-mail',
        fullAccessTitle: 'Chave de API Full Access do Resend necessária',
        fullAccessDesc: 'Broadcasts, segmentos e contatos no Resend exigem uma chave de API Full Access (chaves somente envio não têm acesso). Crie uma chave Full Access no Resend e atualize em Configurações de e-mail.',
        openResendApiKeys: 'Abrir Resend API Keys',
      },
      tabs: {
        broadcasts: 'Broadcasts',
        segmentsSync: 'Segmentos e sincronização',
      },
      table: {
        name: 'Campanha',
        subject: 'Assunto',
        segment: 'Segmento',
        status: 'Status',
        time: 'Agendado / Enviado',
        actions: 'Ações',
        untitled: 'Broadcast sem título',
        sentAt: 'Enviado',
        scheduledAt: 'Agendado',
        createdAt: 'Criado',
        emptyTitle: 'Nenhum broadcast de e-mail ainda',
        emptyDesc: 'Sincronize um segmento de clientes e crie sua primeira campanha de broadcast.',
        viewDetail: 'Ver',
        sendNow: 'Enviar agora',
        schedule: 'Agendar',
        delete: 'Excluir',
      },
      broadcastStatuses: {
        draft: 'Rascunho',
        queued: 'Na fila',
        sending: 'Enviando',
        sent: 'Enviado',
        scheduled: 'Agendado',
        cancelled: 'Cancelado',
      },
      composer: {
        title: 'Novo broadcast de e-mail',
        starterTemplates: 'Modelos rápidos',
        templates: {
          model_launch: 'Lançamento de novo modelo',
          product_update: 'Atualização de produto',
          promo_offer: 'Oferta especial / Bônus de recarga',
        },
        nameLabel: 'Nome da campanha',
        namePlaceholder: 'ex.: Lançamento de modelos Q2',
        segmentLabel: 'Segmento alvo',
        segmentPlaceholder: 'Selecione um segmento do Resend',
        noSegmentsHint: 'Nenhum segmento encontrado ainda.',
        manageSegmentsLink: 'Criar ou sincronizar um segmento',
        subjectLabel: 'Assunto',
        subjectPlaceholder: 'Digite o assunto do e-mail',
        previewTextLabel: 'Texto de pré-visualização',
        previewTextPlaceholder: 'Resumo curto exibido na caixa de entrada (opcional)',
        senderOverridesToggle: 'Sobrescrever remetente (Opcional)',
        fromEmailLabel: 'E-mail remetente personalizado',
        fromNameLabel: 'Nome remetente personalizado',
        replyToLabel: 'Reply-To personalizado',
        htmlContentLabel: 'Conteúdo HTML',
        htmlPlaceholder: 'Cole ou escreva o HTML responsivo do e-mail...',
        viewSplit: 'Dividido',
        viewHtml: 'HTML',
        viewPreview: 'Prévia',
        mergeTagsLabel: 'Inserir tag',
        mergeTagFirstNameTitle: 'Inserir primeiro nome do destinatário com fallback',
        mergeTagUnsubscribeTitle: 'Inserir URL de cancelamento em um clique do Resend',
        previewHeading: 'Pré-visualização isolada em tempo real',
        complianceNote: 'Cabeçalhos List-Unsubscribe e um rodapé de cancelamento em um clique são garantidos automaticamente em todos os broadcasts.',
        testPreviewLabel: 'Enviar prévia de teste',
        testPreviewPlaceholder: "admin{'@'}yourdomain.com",
        sendTestPreview: 'Enviar teste',
        sendingTest: 'Enviando teste...',
        scheduleAtLabel: 'Agendar data e hora de envio',
        saveDraft: 'Salvar rascunho',
        scheduleSend: 'Agendar',
        sendNow: 'Enviar agora',
        saving: 'Salvando...',
        sending: 'Enviando...',
        validationRequired: 'Selecione um segmento alvo e preencha o assunto e o conteúdo HTML.',
        validationTestEmail: 'Digite um endereço de e-mail válido para a prévia de teste.',
        validationScheduleTime: 'Escolha uma data e hora válidas para agendamento.',
      },
      detail: {
        title: 'Detalhes do broadcast',
        from: 'Remetente',
        replyTo: 'Responder para',
        segment: 'Segmento',
        status: 'Status',
        subject: 'Assunto',
        previewText: 'Texto de pré-visualização',
        createdAt: 'Criado em',
        scheduledAt: 'Agendado para',
        sentAt: 'Enviado em',
        htmlPreview: 'Pré-visualização HTML isolada',
      },
      confirmSend: {
        title: 'Confirmar envio do broadcast',
        message: 'Este broadcast será colocado imediatamente na fila para todos os contatos inscritos no segmento selecionado.',
        segmentLabel: 'Segmento alvo',
        subjectLabel: 'Assunto',
        confirmButton: 'Confirmar e enviar agora',
      },
      scheduleDialog: {
        title: 'Agendar broadcast',
        message: 'Escolha a data e a hora em que o Resend deve enviar este rascunho.',
        datetimeLabel: 'Horário de envio',
        confirmButton: 'Agendar broadcast',
      },
      confirmDeleteBroadcast: {
        title: 'Excluir broadcast',
        message: 'Tem certeza de que deseja excluir o broadcast "{name}"? Esta ação não pode ser desfeita.',
      },
      segments: {
        title: 'Segmentos do Resend',
        description: 'Gerencie os segmentos de audiência salvos na sua conta do Resend.',
        createPlaceholder: 'Nome do novo segmento (ex.: Desenvolvedores ativos)',
        createButton: 'Criar segmento',
        emptyTitle: 'Nenhum segmento ainda',
        emptyDesc: 'Crie um segmento aqui ou crie um diretamente ao sincronizar clientes.',
        copyId: 'Copiar ID',
        copiedId: 'Copiado',
        createdAt: 'Criado',
        delete: 'Excluir segmento',
        confirmDeleteTitle: 'Excluir segmento',
        confirmDeleteMessage: 'Excluir o segmento "{name}" do Resend? Os contatos permanecem no Resend, mas são desvinculados deste segmento.',
      },
      sync: {
        title: 'Sincronizar clientes do Sub2API para segmento',
        description: 'Filtre usuários ativos do Sub2API e sincronize-os em um segmento do Resend para broadcasts.',
        targetSegmentLabel: 'Segmento de destino',
        modeExisting: 'Segmento existente',
        modeCreateNew: 'Criar novo segmento',
        newSegmentNamePlaceholder: 'ex.: Clientes pagantes',
        audienceFilterLabel: 'Filtro de audiência',
        filters: {
          all_active: 'Todos os usuários ativos',
          positive_balance: 'Pagantes / Saldo positivo',
          group: 'Grupo específico',
          recent_active: 'Ativos recentemente',
        },
        groupLabel: 'Grupo alvo',
        groupPlaceholder: 'Selecione um grupo',
        daysLabel: 'Ativos nos últimos',
        daysUnit: 'dias',
        limitLabel: 'Limite máximo de contatos',
        limitHint: 'Limite de segurança por execução (1 a 5.000).',
        previewButton: 'Pré-visualizar usuários',
        previewing: 'Carregando...',
        syncButton: 'Sincronizar com o Resend',
        syncing: 'Sincronizando...',
        unsubscribeNote: 'Contatos que já cancelaram a inscrição no Resend são estritamente preservados e nunca serão reinscritos.',
        previewMatchedCount: '{count} usuários correspondentes encontrados',
        previewSampleLabel: 'E-mails de amostra:',
        freeTierWarning: 'Excede o plano gratuito do Resend ({limit} contatos)',
        resultTitle: 'Resumo da sincronização — {segment}',
        metrics: {
          totalMatched: 'Correspondências',
          created: 'Criados',
          linkedExisting: 'Vinculados',
          preservedUnsubscribed: 'Descadastrados preservados',
          skippedInvalid: 'Inválidos ignorados',
          failed: 'Falhas',
        },
        errorsTitle: 'Erros parciais de sincronização (sanitizados):',
        validationTarget: 'Selecione um segmento existente ou informe o nome de um novo segmento.',
        validationGroup: 'Selecione um grupo para o filtro por grupo.',
      },
      toasts: {
        loadFailed: 'Falha ao se comunicar com a API do Resend Broadcasts',
        broadcastCreatedDraft: 'Broadcast salvo como rascunho',
        broadcastSent: 'Broadcast colocado na fila de envio',
        broadcastScheduled: 'Broadcast agendado com sucesso',
        broadcastDeleted: 'Broadcast excluído',
        testSent: 'Prévia de teste enviada para {email} (ID: {id})',
        segmentCreated: 'Segmento "{name}" criado',
        segmentDeleted: 'Segmento excluído',
        syncCompleted: 'Sincronização concluída ({created} criados, {linked} vinculados)',
      },
    }
  },
  keys: {
    title: 'Chaves de API'
  },
  planOps: {
    tags: {
      recommended: 'Recomendado',
      popular: 'Popular',
      new: 'Novo'
    }
  },
  availableChannels: {
    pricing: {
      videoPrice: 'Preço de vídeo',
      unitPerSecond: '/ segundo'
    }
  },
  payment: {
    methods: {
      waffo: 'Waffo Pancake'
    }
  }
}
