// Public-facing French. Untranslated admin screens fall back to English.
import festival from './festival/fr'

export default {
  publicSite: {
    nav: {
      homeLabel: 'Accueil {siteName}',
      mainNavigation: 'Navigation principale',
      console: 'Console',
      models: 'Modèles',
      subscriptions: 'Abonnements',
      quickStart: 'Démarrage rapide',
      helpCenter: 'Centre d’aide',
      apiDocs: 'Documentation API',
      enterConsole: 'Ouvrir la console',
      login: 'Se connecter',
      register: 'S’inscrire',
      lightMode: 'Passer en mode clair',
      darkMode: 'Passer en mode sombre',
      openNavigation: 'Ouvrir la navigation',
      closeNavigation: 'Fermer la navigation',
      switchLanguage: 'Changer de langue : {language}'
    },
    footer: {
      subtitle: 'Connectez vos modèles d’IA via une API unifiée avec gestion des clés et suivi d’utilisation pour développeurs et équipes.',
      help: 'Aide',
      platform: 'Plateforme',
      agreements: 'Mentions légales',
      contact: 'Contact',
      usage: 'Suivi d’utilisation',
      copyright: '© {year} {siteName}. Tous droits réservés.',
      notice: 'Utilisez les services d’IA de manière responsable et conformément aux lois locales et aux conditions d’utilisation.'
    },
    auth: {
      thirdPartyTitle: 'Continuer avec un autre compte',
      thirdPartyHint: 'Autorisation sécurisée via votre fournisseur',
      welcomeDescription: 'Un seul compte pour votre espace IA. Gérez vos clés, suivez votre consommation et accédez à plusieurs modèles.',
      recoveryTitle: 'Retrouvez l’accès à votre compte',
      recoveryDescription: 'Vérifiez votre identité avec votre e-mail associé puis définissez un nouveau mot de passe.',
      passwordTab: 'Mot de passe',
      passkeyTab: 'Clé d’accès',
      loginMethod: 'Choisissez une méthode de connexion',
      passkeyDescription: 'Connectez-vous avec une clé d’accès enregistrée via empreinte digitale, reconnaissance faciale ou verrouillage d’écran.',
      registrationClosed: 'Inscriptions fermées',
      securityHint: 'Protégez votre compte et vos identifiants de connexion',
      loginEyebrow: 'CONNEXION',
      registerEyebrow: 'INSCRIPTION',
      recoveryEyebrow: 'RÉINITIALISATION',
      or: 'ou',
      hidePassword: 'Masquer le mot de passe',
      showPassword: 'Afficher le mot de passe',
      loginHeading: 'Accédez à votre compte',
      loginSocialSubtitle: 'Choisissez un compte tiers ou continuez avec votre e-mail et votre mot de passe.',
      loginEmailSubtitle: 'Connectez-vous avec votre e-mail et votre mot de passe.',
      loginSubmit: 'Se connecter',
      registerHeading: 'Créez votre compte',
      registerSocialSubtitle: 'Choisissez un compte tiers ou inscrivez-vous par e-mail.',
      registerEmailSubtitle: 'Créez votre compte avec votre adresse e-mail.',
      registerOAuthOnlySubtitle: 'Inscrivez-vous avec un fournisseur de connexion tiers activé.',
      registerOAuthOnlyNotice: 'L’inscription directe par e-mail et mot de passe est désactivée. Veuillez choisir un fournisseur tiers pour créer votre compte.',
      registerOAuthOnlyNoProviders: 'L’inscription réservée aux fournisseurs tiers est activée, mais aucun fournisseur n’est actuellement disponible. Veuillez contacter l’administrateur.',
      registerSubmit: 'Créer un compte',
      forgotHeading: 'Récupérer votre mot de passe',
      forgotSubtitle: 'Utilisez l’adresse e-mail associée à votre compte pour réinitialiser le mot de passe.',
      forgotSubmit: 'Envoyer l’e-mail de réinitialisation'
    },
    market: {
      home: 'Accueil',
      heading: 'Catalogue des modèles',
      homeTitle: 'Une API pour de nombreux modèles d’IA',
      explore: 'Explorer les modèles',
      featured: 'Modèles mis en avant',
      featuredDescription: 'Comparez les modèles et les tarifs selon les groupes disponibles.',
      overview: 'Modèles par fournisseur',
      overviewDescription: 'Parcourez les fournisseurs présents dans le catalogue.',
      availableModels: 'Modèles disponibles',
      providers: 'Fournisseurs',
      groups: 'Groupes disponibles',
      search: 'Rechercher modèles, fournisseurs ou groupes',
      type: 'Type de facturation',
      allTypes: 'Tous les types',
      text: 'Jeton',
      images: 'Image',
      video: 'Vidéo',
      sort: 'Trier par',
      defaultSort: 'Tarif du groupe',
      latest: 'Ajoutés récemment',
      byName: 'Nom du modèle',
      byInputPrice: "Prix d'entrée croissant",
      byOutputPrice: 'Prix de sortie croissant',
      bySavings: 'Plus grande économie',
      input: 'Prix d’entrée',
      output: 'Prix de sortie',
      cache: 'Prix lecture cache',
      billing: 'Mode de facturation',
      details: 'Voir les détails',
      priceNote: 'Les cartes affichent les tarifs de base du groupe indiqué. Ouvrez les détails pour voir tous les groupes et règles.',
      offerCount: '{count} offres de groupe',
      comparisonPriceNote: 'Tarifs affichés pour les heures standard. Sélectionnez un modèle pour les règles complètes.',
      unitPrice: 'Prix unitaire',
      originalPrice: 'Prix initial',
      discountedPrice: 'Prix remisé',
      appliedPrice: 'Prix appliqué',
      scrollPrices: 'Faites défiler pour voir tous les tarifs'
    },
    modelDetail: {
      provider: 'Fournisseur',
      availableGroups: 'Groupes disponibles',
      apiDescription: 'Copiez l’identifiant du modèle et le point de terminaison pour configurer votre client.',
      overviewTitle: 'Présentation du modèle',
      overviewIntro: 'Choisissez un groupe pour afficher ses tarifs et règles de facturation.',
      pricingSummary: 'Tarifs de base',
      pricingSummaryHint: 'Tarifs de base du groupe sélectionné en heures standard. Règles complètes ci-dessous.',
      fullPricing: 'Règles de facturation complètes',
      pricingUnavailable: 'Tarifs indisponibles',
      perMillionTokens: '/ 1M jetons',
      requestUnitPrice: 'Prix par requête',
      groupInformation: 'Informations du groupe',
      overview: 'Aperçu',
      performance: 'Performances',
      api: 'API',
      apiBase: 'URL de base API',
      modelId: 'ID du modèle',
      dynamicBilling: 'Tarification dynamique',
      copy: 'Copier {item}'
    },
    modelPage: {
      breadcrumbLabel: 'Fil d’Ariane',
      breadcrumbPricing: 'Tarifs des modèles IA',
      heading: 'Tarifs API & Passerelle {model}',
      saveVsOfficial: 'Économisez {percent}% vs officiel',
      seoTitle: 'Tarifs API {model}',
      seoTitleWithSavings: 'Tarifs API {model} — Économisez {percent}% vs officiel',
      seoDescription: 'Accédez à {model} ({provider}) via une passerelle API unifiée avec tarifs transparents par jeton, latence en temps réel et clés API instantanées.',
      seoDescriptionWithPrice: 'Accédez à {model} ({provider}) dès {input}/1M en entrée et {output}/1M en sortie via une passerelle API unifiée. Métriques TTFT/TPS en direct et zéro rétention.',
      seoDescriptionWithSavings: 'Accédez à {model} ({provider}) et économisez {percent}% par rapport au tarif officiel — dès {input}/1M en entrée et {output}/1M en sortie.',
      subtitle: 'Comparez les tarifs officiels et remisés de {provider}, les groupes disponibles, la latence en direct et la configuration API prête à l’emploi pour {model}.',
      ctaPlayground: 'Essayer dans le Playground',
      ctaGetKey: 'Obtenir une clé API',
      ctaQuickstart: 'Guide de démarrage rapide',
      pricingSectionTitle: 'Tarifs et offres par groupe',
      offersTableTitle: 'Toutes les offres de groupe disponibles',
      offersTableHint: 'Comparez les tarifs effectifs de chaque groupe proposant {model}.',
      performanceSectionTitle: 'Performances et disponibilité en direct',
      apiSectionTitle: 'Configuration API rapide',
      apiSectionSubtitle: 'Utilisez cette URL de base et cet identifiant de modèle dans OpenAI SDK, Anthropic SDK, Claude Code, Codex CLI ou Cursor.',
      curlExampleLabel: 'Exemple cURL',
      copyCurl: 'Copier cURL',
      relatedTitle: 'Modèles IA associés',
      relatedSubtitle: 'Comparez les tarifs et performances en direct des autres modèles sur {siteName}.',
      notFoundTitle: 'Modèle introuvable',
      notFoundDescription: 'Impossible de trouver « {model} » dans le catalogue public. Il a peut-être été renommé, retiré ou nécessite une connexion.',
      backToCatalog: 'Parcourir tous les modèles IA',
      backToHome: 'Retour à l’accueil',
      loadErrorTitle: 'Impossible de charger les tarifs du modèle',
      loadErrorDescription: 'Le catalogue des modèles est momentanément inaccessible. Veuillez réessayer.',
      pageLink: 'Page tarifs',
      openDedicatedPage: 'Ouvrir la page tarifs dédiée à {model}'
    },
    performance: {
      range: 'Période',
      ranges: {
        '24h': 'Dernières 24 heures',
        '7d': '7 derniers jours',
        '30d': '30 derniers jours'
      },
      autoRefresh: 'Actualisation auto',
      refresh: 'Actualiser',
      updatedAt: 'Mis à jour à {time}',
      allGroups: 'Tous les groupes',
      group: 'Groupe',
      tps: 'TPS',
      tpsHint: 'Jetons de sortie par seconde',
      averageLatency: 'Latence moyenne',
      latencyHint: 'Du début de la requête à la fin de la réponse',
      successRate: 'Taux de succès',
      successRateHint: 'Sur la période et le groupe sélectionnés',
      averageTtft: 'Temps moyen au premier jeton',
      groupTitle: 'Performances par groupe',
      groupDescription: 'Latence moyenne, TTFT, TPS et taux de succès',
      latencyTitle: 'Tendance de latence ({range})',
      latencyDescription: 'Temps moyen au premier jeton',
      availabilityTitle: 'Disponibilité ({range})',
      availabilityDescription: 'Le taux de succès exclut les erreurs ignorées par le moniteur et inclut la tranche en cours.',
      incidents: '{count} tranches affectées',
      failures: '{count} requêtes en échec',
      abnormal: 'Tranche affectée',
      noData: 'Aucune donnée',
      loading: 'Chargement des performances…',
      loadError: 'Impossible de charger les performances',
      retry: 'Réessayer'
    },
    models: {
      filter: 'Filtrer',
      searchLabel: 'Rechercher des modèles',
      searchPlaceholder: 'Rechercher des modèles...',
      title: 'Modèles',
      subtitle: 'Découvrez, comparez et choisissez le modèle d’IA adapté à vos besoins',
      priceDescription: 'Notes tarifaires',
      allProviders: 'Tous les fournisseurs',
      modelCount: '{count} modèles',
      groupCount: '{count} groupes',
      exportCsv: 'Exporter CSV',
      exportCsvLabel: 'Exporter les modèles actuels en CSV',
      rate: 'Tarif',
      viewMode: 'Affichage des modèles',
      cardView: 'Vue cartes',
      tableView: 'Vue tableau',
      clearFilters: 'Effacer les filtres',
      copyName: 'Copier le nom du modèle',
      copyNameLabel: 'Copier le nom du modèle {model}',
      priceDetails: 'Voir les tarifs',
      priceDetailsLabel: 'Voir les détails tarifaires de {model}',
      mediaPriceLabel: 'Prix unitaire en période standard',
      tokenPriceLabel: 'Prix d’entrée et de sortie par million de jetons en période standard',
      tieredPricing: 'Tarification par paliers',
      timePricing: 'Tarification horaire',
      subscription: 'Abonnement',
      exclusive: 'Exclusif',
      priceNote: 'Les cartes affichent les tarifs de base. Sélectionnez un modèle pour le cache, les paliers et les plages horaires.',
      filterModels: 'Filtrer les modèles',
      closeFilters: 'Fermer les filtres',
      provider: 'Fournisseur',
      group: 'Groupe',
      allGroups: 'Tous les groupes',
      baseContextPrice: 'Ce groupe utilise la tarification de contexte de base.',
      allRates: 'Tous les tarifs',
      resetFilters: 'Réinitialiser les filtres',
      showModels: 'Voir {count} modèles',
      modelDetails: 'Détails du modèle',
      closeDetails: 'Fermer les détails du modèle',
      imageBilling: 'Par image',
      videoBilling: 'Facturation vidéo',
      requestBilling: 'Par requête',
      tokenBilling: 'À l’usage',
      inputLabel: 'Entrée ',
      outputLabel: 'Sortie ',
      csv: {
        provider: 'Fournisseur',
        model: 'Modèle',
        group: 'Groupe',
        billingMode: 'Mode de facturation',
        effectiveRate: 'Tarif effectif',
        inputPrice: 'Prix entrée canal USD/jeton',
        outputPrice: 'Prix sortie canal USD/jeton',
        cacheWritePrice: 'Prix écriture cache canal USD/jeton',
        cacheReadPrice: 'Prix lecture cache canal USD/jeton',
        requestPrice: 'Prix par requête canal USD',
        pricing: 'JSON tarifaire complet du canal',
        longContextBasis: 'Base tarifaire contexte long',
        timePricing: 'JSON tarification horaire',
        peakPricing: 'JSON tarification heures de pointe',
        officialPricing: 'JSON tarifaire officiel de référence'
      }
    },
    subscriptionPlans: {
      documentTitle: 'Abonnements',
      eyebrow: 'Abonnements',
      heading: 'Abonnements et Modèles Inclus',
      subtitle: 'Choisissez un forfait API IA mensuel ou à fenêtre glissante et consultez chaque modèle inclus ainsi que son tarif effectif de déduction.',
      plansCountBadge: '{count} forfaits',
      modelsCountBadge: '{count} modèles',
      browsePaygCta: 'Modèles à l’usage',
      manageSubscriptionsCta: 'Mes abonnements',
      getStartedCta: 'Commencer gratuitement',
      loadErrorTitle: 'Impossible de charger les abonnements',
      loadErrorDescription: 'Veuillez vérifier votre connexion et réessayer.',
      retry: 'Réessayer',
      emptyTitle: 'Aucun abonnement disponible pour le moment',
      emptyDescription: 'Nos abonnements sont en cours de configuration. Vous pouvez dès maintenant consulter tous les modèles à l’usage et leurs tarifs par jeton.',
      disabledTitle: 'Les abonnements sont actuellement désactivés',
      disabledDescription: 'L’accès API à l’usage reste disponible avec recharge immédiate du solde.',
      offBadge: '-{percent} %',
      approxCny: '≈ ¥{amount}',
      validityDay: '{count} jour',
      validityDays: '{count} jours',
      validityWeek: 'semaine',
      validityMonth: 'mois',
      validityYear: 'an',
      quotaHeading: 'Quotas et multiplicateurs',
      rollingWindowLabel: 'Fenêtre glissante',
      rollingWindowValue: '{limit} / {hours}h',
      dailyLimitLabel: 'Limite quotidienne',
      weeklyLimitLabel: 'Limite hebdomadaire',
      monthlyLimitLabel: 'Limite mensuelle',
      unlimitedQuota: 'Illimité',
      deductionRateLabel: 'Multiplicateur de groupe',
      peakRateBadge: 'Pointe ×{rate} ({start}–{end})',
      extraUsageBadge: 'Dépassement sur solde',
      autoRenewBadge: 'Renouvellement auto',
      multiModelBadge: 'Pool multimodèle',
      includedModelsHeading: 'Modèles inclus ({count})',
      viewModelPricing: 'Voir les tarifs',
      moreModels: '+{count} de plus',
      modelsByGroupFallback: 'Inclut tous les modèles actifs routés vers ce groupe d’abonnement.',
      subscribeNowCta: 'S’abonner maintenant',
      signUpToSubscribeCta: 'S’inscrire et s’abonner',
      contactToSubscribeCta: 'Contacter le support',
      matrixHeading: 'Modèles Inclus et Tarifs de Déduction',
      matrixSubtitle: 'Chaque appel API est déduit de votre quota d’abonnement aux tarifs effectifs ci-dessous, comparés directement aux tarifs officiels.',
      allPlansTab: 'Tous les forfaits',
      searchPlaceholder: 'Rechercher un modèle, fournisseur ou forfait...',
      searchLabel: 'Rechercher les modèles inclus',
      allProviders: 'Tous les fournisseurs',
      clearFilters: 'Réinitialiser',
      colModel: 'Modèle',
      colProvider: 'Fournisseur',
      colPlans: 'Forfait',
      colSubscriptionRate: 'Tarif de déduction',
      colOfficialPrice: 'Référence officielle',
      colSavings: 'Économie',
      inputShort: 'Entr.',
      outputShort: 'Sort.',
      cacheShort: 'Cache',
      perMillionUnit: '/ 1M',
      saveBadge: '-{percent} %',
      noMatchingModelsTitle: 'Aucun modèle ne correspond à votre filtre',
      noMatchingModelsDesc: 'Essayez d’effacer votre recherche ou de choisir un autre forfait ou fournisseur.',
      matrixFootNote: 'Le quota d’abonnement est calculé en USD selon le multiplicateur du groupe et les tarifs personnalisés par modèle. Les tarifs officiels sont fournis à titre comparatif.'
    }
  },
  publicHome: {
    documentTitle: 'Accueil',
    siteSubtitle: 'Passerelle API d’IA',
    announcement: {
      newModel: 'Nouveau modèle',
      label: 'Découvrir le nouveau modèle {model}',
      unifiedApi: 'Une seule API',
      simplifyDevelopment: 'Créez des applications d’IA simplement'
    },
    hero: {
      title: 'Une seule API',
      subtitle: 'Connectez-vous aux meilleurs modèles du monde',
      description: 'Accédez aux principaux modèles d’IA via une seule API. Passez moins de temps sur l’intégration et plus sur vos produits.'
    },
    actions: {
      dashboard: 'Ouvrir la console',
      getStarted: 'Commencer',
      documentation: 'Documentation'
    },
    getStarted: {
      title: 'Démarrez avec {siteName}',
      description: 'Créez une clé API pour appeler vos modèles depuis votre application.'
    },
    services: {
      eyebrow: 'Conçu pour les développeurs',
      title: 'Tout ce qu’il faut pour construire',
      description: 'De l’accès aux modèles au suivi d’usage pour chaque projet',
      unifiedApi: {
        title: 'Accès API unifié',
        description: 'Connectez vos fournisseurs via une passerelle unique avec des formats API familiers.'
      },
      modelSelection: {
        title: 'Choix flexible de modèles',
        description: 'Sélectionnez les modèles disponibles pour le chat, le code et la création.'
      },
      usage: {
        title: 'Suivi clair de l’usage',
        description: 'Consultez requêtes, jetons consommés et coûts détaillés dans la console.'
      },
      costs: {
        title: 'Coûts lisibles et maîtrisés',
        description: 'Planifiez vos appels selon les tarifs des modèles, l’usage réel et vos quotas.'
      },
      keys: {
        title: 'Clés API dédiées',
        description: 'Créez et gérez des clés API avec permissions et quotas par application.'
      },
      multimodal: {
        title: 'Expériences multimodales',
        description: 'Intégrez texte, images et autres capacités prises en charge dans vos produits.'
      }
    },
    quickstart: {
      eyebrow: 'Démarrage rapide',
      title: 'Connectez-vous en quelques lignes',
      description: 'Gardez vos outils habituels et ajoutez l’IA en trois étapes',
      dashboard: {
        title: 'Ouvrez votre console',
        description: 'Consultez votre compte et gérez vos services d’IA.'
      },
      register: {
        title: 'Créez votre compte',
        description: 'Inscrivez-vous pour gérer vos modèles et requêtes dans la console.'
      },
      login: {
        title: 'Connectez-vous',
        description: 'Connectez-vous pour gérer vos modèles et requêtes dans la console.'
      },
      createKey: {
        title: 'Créez une clé API',
        description: 'Générez une clé dédiée et configurez ses permissions et son quota.'
      },
      connectApp: {
        title: 'Connectez votre application',
        description: 'Définissez le point de terminaison et la clé, puis choisissez un modèle disponible.'
      },
      apiEndpoint: 'Point de terminaison API',
      copyEndpoint: 'Copier le point de terminaison'
    },
    examples: {
      protocolsLabel: 'Exemples de protocoles API',
      protocols: {
        chat: 'Chat',
        responses: 'Responses',
        claude: 'Claude',
        gemini: 'Gemini'
      },
      request: 'REQUÊTE',
      response: 'RÉPONSE',
      copy: 'Copier',
      copied: 'Copié',
      copyRequest: 'Copier l’exemple de requête',
      requestCopied: 'Exemple de requête copié',
      requestLabel: 'Format de requête d’exemple',
      responseLabel: 'Format de réponse d’exemple',
      example: 'Exemple',
      note: 'Exemple de format uniquement. Remplacez la clé et l’ID du modèle par les vôtres.',
      prompt: 'Bonjour !',
      reply: 'Bonjour ! Comment puis-je vous aider aujourd’hui ?'
    },
    applications: {
      eyebrow: 'Pensé pour vos idées',
      title: 'Une plateforme, des possibilités infinies',
      description: 'Des tâches quotidiennes jusqu’à votre prochain produit',
      chat: {
        title: 'Conversations IA',
        description: 'Créez des assistants, du support client et des outils de connaissance.'
      },
      coding: {
        title: 'Développement logiciel',
        description: 'Générez, comprenez et déboguez du code plus rapidement.'
      },
      writing: {
        title: 'Création de contenu',
        description: 'Rédigez, traduisez et structurez vos textes en partant d’une idée.'
      },
      images: {
        title: 'Création d’images',
        description: 'Transformez vos idées en visuels avec les modèles d’image disponibles.'
      },
      analysis: {
        title: 'Analyse de données',
        description: 'Résumez des informations complexes et extrayez les points essentiels.'
      }
    },
    capabilities: {
      label: 'Capacités de la plateforme',
      unifiedApi: {
        title: 'Une connexion',
        description: 'Compatible avec les principaux protocoles API'
      },
      models: {
        title: 'Votre choix',
        description: 'Choisissez les modèles adaptés à vos besoins'
      },
      usage: {
        title: 'Usage transparent',
        description: 'Consultez vos requêtes et vos coûts'
      },
      control: {
        title: 'Votre contrôle',
        description: 'Gérez clés et quotas au même endroit'
      }
    }
  },
  modelPlaza: {
    title: 'Place des modèles',
    description: 'Parcourez les modèles disponibles et tarifs par groupe',
    loading: 'Chargement...',
    empty: 'Aucun groupe à afficher',
    loadFailed: 'Échec du chargement de la place des modèles',
    noSearchResult: 'Aucun modèle correspondant',
    anonymousHint: 'Affichage des modèles publics uniquement. D’autres modèles phares, groupes exclusifs et tarifs personnels peuvent être disponibles après connexion.',
    filters: {
      platformLabel: 'Plateforme',
      groupLabel: 'Groupe',
      allGroups: 'Tous les groupes',
      rateLabel: 'Tarif',
      allRates: 'Tous les tarifs',
      modelLabel: 'Modèle',
      searchPlaceholder: 'Rechercher des modèles',
      all: 'Tous',
      resetFilters: 'Réinitialiser les filtres',
      clearFilters: 'Effacer les filtres',
      autoRelaxedHint: 'Le filtre en conflit a été réinitialisé sur Tous'
    },
    badges: {
      exclusive: 'Exclusif',
      subscription: 'Abonnement'
    },
    detail: {
      noModels: 'Aucun modèle configuré pour ce groupe',
      noPricing: 'Tarification non configurée',
      peakNote: 'Heures de pointe {window} : multiplicateur ×{multiplier}',
      independentRateItemImage: 'Image ×{multiplier}',
      independentRateItemVideo: 'Vidéo ×{multiplier}',
      independentRateItemTool: 'Outils ×{multiplier}',
      independentRateNote: 'Tarif de facturation indépendant : {items} (multiplicateur fixe ; n’hérite pas du tarif de groupe ou personnel)',
      longContextDisabledNote: 'La tarification par paliers de long contexte est désactivée pour ce groupe : les requêtes au-delà du seuil sont facturées au tarif de base'
    },
    table: {
      model: 'Modèle',
      input: 'Entrée',
      output: 'Sortie',
      cache: 'Cache',
      cacheWrite: 'Écriture',
      cacheRead: 'Lecture',
      cacheWriteShort: 'É',
      cacheReadShort: 'L',
      tierHint: 'Toute la requête est facturée au palier correspondant au contexte total (entrée + écriture cache + lecture cache)',
      tierHintMarginal: 'Seule la part au-dessus du seuil est facturée à ce palier ; la sortie reste inchangée',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: 'Lorsque l’effort de raisonnement transmis est {effort}, la facturation et le quota sont multipliés par {multiplier}. Les niveaux non configurés utilisent 1×',
      marginalBadge: 'paliers sur excédent',
      timePricingHint: 'Les requêtes sur cette plage ({timezone}) sont facturées à {rate}x (tarif {base} × multiplicateur de plage {multiplier})',
      timePricingHintWeekdays: 'Uniquement en semaine (lun–ven), les requêtes sur cette plage ({timezone}) sont facturées à {rate}x (tarif {base} × multiplicateur de plage {multiplier}) ; le week-end utilise le tarif standard',
      timePricingHintPeak: ' ; ce tarif exclut les heures de pointe — en cas de chevauchement avec {window}, la part concernée est multipliée par ×{multiplier}',
      timePricingRowHint: 'Les requêtes sur cette plage ({timezone}) sont facturées aux tarifs de cette ligne',
      timePricingRowHintWeekdays: 'Uniquement en semaine (lun–ven), cette plage ({timezone}) utilise ces tarifs ; le week-end utilise les tarifs standard',
      timePricingRowHintPeak: ' ; ces tarifs excluent les heures de pointe — en cas de chevauchement avec {window}, la part concernée est multipliée par ×{multiplier}',
      timePricingPeak: 'Heures de pointe',
      timePricingWeekdays: 'Semaine',
      timePricingRateHint: 'Tarif effectif {rate} × multiplicateur de plage {multiplier}',
      paidPrice: 'Votre tarif (remisé)',
      officialPrice: 'Tarif officiel',
      rate: 'Tarif',
      unitPerMillion: '$ / 1M jetons',
      unitPerMillionCny: '¥ / 1M jetons',
      unitPerMillionNeutral: '/ 1M jetons',
      perUnitRequest: '/ requête',
      perUnitImage: '/ image',
      perUnitVideo: '/ s',
      perUnitPage: '/ page',
      perUnitMillionChars: '/ 1M car.',
      perUnitHour: '/ h',
      perRequest: 'Par requête',
      perImage: 'Par image',
      perVideo: 'Par seconde',
      perTool: 'Outil',
      billingLabel: 'ID de facturation',
      toolSearch: 'Recherche web & images',
      toolFetch: 'Récupération web',
      toolOcr: 'OCR de documents',
      toolTts: 'Synthèse vocale TTS',
      toolAsr: 'Reconnaissance vocale ASR',
      customReference: 'Personnalisé',
      customReferenceHint: 'Ce groupe dispose d’un tarif personnalisé pour ce modèle ; la colonne de référence affiche votre prix de base personnalisé tandis que les paliers long contexte suivent le barème officiel.',
      copyModelId: 'Copier l’ID du modèle {model}'
    },
    nav: {
      login: 'Se connecter',
      backToDashboard: 'Retour à la console'
    }
  },
  pagination: {
    previous: 'Précédent',
    next: 'Suivant'
  },
  common: {
    loading: 'Chargement...',
    submitting: 'Envoi...',
    justNow: 'à l’instant',
    peakRateTooltip: 'Tarif pointe : {window}',
    peakRateImageNote: ' ; les jetons d’image facturés au jeton sont aussi concernés, la facturation par image reste inchangée',
    save: 'Enregistrer',
    saved: 'Enregistré',
    deleted: 'Supprimé',
    cancel: 'Annuler',
    delete: 'Supprimer',
    edit: 'Modifier',
    create: 'Créer',
    apply: 'Appliquer',
    clear: 'Effacer',
    creating: 'Création...',
    required: 'Obligatoire',
    sending: 'Envoi...',
    tryAgain: 'Veuillez réessayer',
    update: 'Mettre à jour',
    confirm: 'Confirmer',
    reset: 'Réinitialiser',
    search: 'Rechercher',
    filter: 'Filtrer',
    export: 'Exporter',
    import: 'Importer',
    actions: 'Actions',
    status: 'Statut',
    name: 'Nom',
    email: 'E-mail',
    password: 'Mot de passe',
    submit: 'Valider',
    back: 'Retour',
    next: 'Suivant',
    yes: 'Oui',
    no: 'Non',
    all: 'Tous',
    none: 'Aucun',
    selectAll: 'Tout sélectionner',
    noData: 'Aucune donnée',
    expand: 'Développer',
    collapse: 'Réduire',
    success: 'Succès',
    error: 'Erreur',
    critical: 'Critique',
    warning: 'Avertissement',
    info: 'Information',
    active: 'Actif',
    inactive: 'Inactif',
    more: 'Plus',
    close: 'Fermer',
    toggleMenu: 'Afficher/masquer le menu',
    userMenu: 'Menu utilisateur',
    pageNotFound: 'Page introuvable',
    enabled: 'Activé',
    disabled: 'Désactivé',
    total: 'Total',
    balance: 'Solde',
    availableBalance: 'Solde disponible',
    frozenBalance: 'Solde gelé',
    totalBalance: 'Solde total',
    available: 'Disponible',
    copiedToClipboard: 'Copié dans le presse-papiers',
    copied: 'Copié',
    copyFailed: 'Échec de la copie',
    verifying: 'Vérification...',
    processing: 'Traitement...',
    contactSupport: 'Contacter le support',
    add: 'Ajouter',
    invalidEmail: 'Veuillez saisir une adresse e-mail valide',
    optional: 'facultatif',
    selectOption: 'Sélectionner une option',
    "selectKeyboardHint": "↑↓ choisir · Entrée confirmer · Échap fermer",
    "sortAscending": "Croissant",
    "sortDescending": "Décroissant",
    "todayUsed": "Utilisé aujourd’hui",
    "quickRecharge": {
      "heading": "Accès rapides",
      "online": "Recharger",
      "redeemCode": "Utiliser un code",
      "billing": "Commandes",
    },
    searchPlaceholder: 'Rechercher...',
    noOptionsFound: 'Aucune option trouvée',
    noGroupsAvailable: 'Aucun groupe disponible',
    unknownError: 'Une erreur inconnue est survenue',
    saving: 'Enregistrement...',
    selectedCount: '({count} sélectionnés)',
    refresh: 'Actualiser',
    autoRefresh: {
      title: 'Actualisation auto',
      enable: 'Activer l’actualisation auto',
      countdown: 'Actualisation auto : {seconds}s',
      seconds: '{n} secondes'
    },
    view: 'Voir',
    settings: 'Paramètres',
    chooseFile: 'Choisir un fichier',
    upload: 'Téléverser',
    remove: 'Retirer',
    noFileSelected: 'Aucun fichier sélectionné',
    selectedFile: 'Sélectionné : {name}',
    fileReadFailed: 'Échec de lecture du fichier',
    selectImageFile: 'Veuillez sélectionner une image',
    fileTooLargeKb: 'Fichier trop volumineux ({size} Ko), maximum {max} Ko',
    copy: 'Copier',
    notAvailable: 'N/D',
    now: 'Maintenant',
    today: 'Aujourd’hui',
    tomorrow: 'Demain',
    unknown: 'Inconnu',
    minutes: 'min',
    time: {
      never: 'Jamais',
      justNow: 'À l’instant',
      minutesAgo: 'il y a {n} min',
      hoursAgo: 'il y a {n} h',
      daysAgo: 'il y a {n} j',
      countdown: {
        daysHours: '{d}j {h}h',
        hoursMinutes: '{h}h {m}m',
        minutes: '{m}m',
        withSuffix: '{time} restant'
      }
    }
  },
  docs: {
    title: 'Documentation',
    adminTitle: 'Gestion de la documentation',
    console: 'Console',
    categories: 'Catégories',
    onThisPage: 'Sur cette page',
    search: 'Rechercher',
    searchPlaceholder: 'Rechercher dans toute la documentation',
    searchHint: 'Recherchez des titres, du texte et des exemples de code.',
    noResults: 'Aucun document correspondant',
    notFound: 'Ce document est indisponible',
    empty: 'Aucun document disponible pour le moment',
    unavailable: 'Ce mode du site restreint l’accès à la documentation',
    loadFailed: 'Impossible de charger la documentation',
    retry: 'Réessayer',
    back: 'Retour à la documentation',
    public: 'Public',
    authenticated: 'Utilisateurs connectés',
    previous: 'Précédent',
    next: 'Suivant',
    more: 'Continuer la lecture',
    copy: 'Copier',
    copied: 'Copié',
    copyFailed: 'Échec de la copie',
    note: 'Note',
    tip: 'Astuce',
    important: 'Important',
    warning: 'Avertissement',
    caution: 'Attention',
    articles: 'Articles',
    categoryTranslateAll: 'Traduire toutes les catégories',
    categoryI18nTitle: 'Noms de catégorie localisés',
    categoryI18nHint: 'Laissez vide pour utiliser le nom par défaut.',
    categoryAutoTranslate: 'Traduction automatique',
    categoryTranslating: 'Traduction...',
    categoryTranslateProgress: 'Traduction des catégories ({current}/{total})...',
    categoryTranslateSuccess: 'Traductions remplies. Enregistrez pour appliquer.',
    categoryTranslateFailed: 'Échec de la traduction des catégories. Vérifiez les paramètres de traduction.',
    categoryTranslateAllSuccess: 'Catégories traduites : {translated} mises à jour, {skipped} ignorées.',
    categoryTranslateAllWithErrors: 'Catégories traduites avec erreurs : {translated} mises à jour, {skipped} ignorées, {failed} en échec.',
    translation: {
      title: "Traductions de l'article",
      hint: 'Traduit le titre, le résumé, les champs SEO et le Markdown enregistrés via le moteur configuré (Bilibili ou OpenAI). Les traductions s’exécutent en arrière-plan et sont publiées avec l’article.',
      settings: 'Paramètres de traduction',
      source: 'Langue source',
      queue: 'Lancer les traductions',
      queueing: 'Envoi...',
      selectAll: 'Tout sélectionner',
      selectNone: 'Tout désélectionner',
      missing: 'Non traduit',
      queued: 'En attente',
      running: 'Traduction en cours',
      ready: 'Prêt',
      live: 'Publié',
      stale: 'Source modifiée',
      failed: 'Échec',
      retrying: 'Nouvelle tentative',
      open: 'Voir la traduction',
      statusFailed: 'Impossible de charger le statut des traductions.',
      queuedToast: 'Tâches de traduction ajoutées à la file. Elles s’exécutent en arrière-plan.',
      availableLanguages: 'Également disponible en'
    }
  },
  home: {
    viewOnGithub: 'Voir sur GitHub',
    viewDocs: 'Voir la documentation',
    docs: 'Docs',
    switchToLight: 'Mode clair',
    switchToDark: 'Mode sombre',
    dashboard: 'Tableau de bord',
    login: 'Connexion',
    getStarted: 'Commencer',
    goToDashboard: 'Aller au tableau de bord'
  },
  operations: {
    sourceQuestion: 'Comment nous avez-vous connus ?',
    optional: 'Facultatif',
    noSourceSelected: 'Je préfère ne pas répondre',
    sourceNote: 'Dites-nous où vous avez entendu parler de nous',
    sourceLabels: {
      google: 'Recherche Google',
      bing: 'Recherche Bing',
      friend: 'Recommandation d’un ami',
      blog_forum: 'Blog ou forum technique',
      other: 'Autre',
      unknown: 'Non renseigné'
    },
    notifications: 'Centre de notifications',
    notificationHistory: 'Toutes les notifications',
    notificationPreferences: 'Notifications de groupes',
    notificationPreferencesHint: 'Choisissez les groupes dont vous souhaitez recevoir les annonces de lancement, retrait ou changement tarifaire.',
    subscribed: 'Abonné',
    unsubscribed: 'Désabonné',
    noAvailableGroups: 'Aucun groupe disponible.',
    subscriptionGroup: 'Groupe d’abonnement',
    standardBalanceGroup: 'Groupe de solde standard',
    notificationGroup: 'Groupe',
    groupPreferencesPartial: 'Certains groupes n’ont pas pu être chargés.',
    clearGroupFilter: 'Effacer le filtre de groupe',
    kind: {
      price_increase: 'Hausse de tarif',
      price_decrease: 'Baisse de tarif',
      new_plan: 'Nouveau forfait',
      plan_unlisted: 'Forfait retiré',
      new_group: 'Nouveau groupe',
      group_unlisted: 'Groupe retiré',
      system: 'Annonce système',
      activity: 'Événement'
    },
    unreadOnly: 'Non lues uniquement',
    audienceModes: {
      all: 'Tous les utilisateurs',
      groups: 'Groupes sélectionnés',
      users: 'Utilisateurs sélectionnés'
    },
    selectGroups: 'Sélectionnez un ou plusieurs groupes',
    invalidAudience: 'Sélectionnez au moins un groupe ou saisissez des IDs utilisateur valides.',
    linkedTarget: 'Groupe ou forfait lié',
    linkedPlan: 'Forfaits d’abonnement',
    noLinkedTarget: 'Aucun groupe ou forfait lié',
    selectStandardGroup: 'Sélectionnez un groupe de solde standard',
    openPlan: 'Voir le forfait',
    openGroup: 'Voir le groupe',
    groupUnavailable: 'Ce groupe est actuellement indisponible.',
    standardRateMultiplier: 'Multiplicateur de tarif de base',
    noNotifications: 'Aucune notification',
    planUnavailable: 'Ce forfait d’abonnement est actuellement indisponible.',
    unreadCount: 'Non lues'
  },
  channelStatus: {
    websiteStatus: 'État du site',
    uptime: {
      up: 'Opérationnel',
      down: 'Erreur',
      maintenance: 'Maintenance',
      unknown: 'Inconnu'
    },
    opensInNewTab: '(s’ouvre dans un nouvel onglet)'
  },
  nav: {
    dashboard: 'Tableau de bord',
    emailBroadcasts: 'Diffusions e-mail',
    apiKeys: 'Clés API',
    playground: 'Playground',
    playgroundDescription: 'Testez les modèles IA en direct avec télémétrie en streaming et estimation d’économies',
    teams: 'Équipes',
    teamsDescription: 'Partagez un solde USD commun avec plafonds par membre et suivi d’utilisation',
    usage: 'Utilisation',
    profile: 'Profil',
    modelPlaza: 'Place des modèles',
    lightMode: 'Mode clair',
    language: 'Langue',
    darkMode: 'Mode sombre',
    collapse: 'Réduire',
    expand: 'Développer',
    logout: 'Déconnexion',
    docs: 'Docs',
    channelStatus: 'État des canaux',
    recharge: 'Recharger',
    mySubscriptions: 'Mes abonnements',
    sections: {
      overview: 'Vue d’ensemble',
      resources: 'Ressources',
      operations: 'Opérations',
      system: 'Système',
      workspace: 'Espace de travail',
      services: 'Services',
      billing: 'Facturation et récompenses',
      account: 'Compte'
    }
  },
  errors: {
    pageNotFound: 'Page introuvable',
    pageNotFoundDescription: 'La page que vous recherchez n’existe pas ou a été déplacée.',
    goBack: 'Retour',
    goToDashboard: 'Aller au tableau de bord',
    goToHome: 'Aller à l’accueil',
    needHelp: 'Besoin d’aide ?',
    contactSupport: 'Contacter le support'
  },
  seo: {
    home: {
      title: 'Passerelle API IA Unifiée pour Claude, GPT et Gemini',
      description: 'Accédez à Claude, GPT et Gemini via une API compatible OpenAI et Anthropic. Compatible Claude Code, Cursor et Codex CLI, tarifs réduits et Zéro Rétention de Données.'
    },
    market: {
      title: 'Tarifs des Modèles IA et Comparatif API',
      description: 'Comparez les tarifs des jetons d’entrée, de sortie et de cache des modèles d’IA publics. Connectez-vous pour voir les modèles et tarifs disponibles pour votre compte.'
    },
    plans: {
      title: 'Abonnements API IA et Modèles Inclus',
      description: 'Comparez nos formules d’abonnement API IA, les modèles inclus, les quotas glissants et les tarifs remisés par modèle.'
    },
    docs: {
      title: 'Documentation de l’API',
      description: 'Connectez-vous à l’API IA unifiée, configurez les SDK OpenAI, Anthropic et Gemini, intégrez des agents de code et gérez vos clés API.'
    },
    quickstart: {
      title: 'Guide de Démarrage Rapide — Claude Code, Cursor & Codex CLI',
      description: 'Créez votre clé API et envoyez votre première requête en streaming en quelques minutes. Configuration directe pour Claude Code, Cursor, Codex CLI et SDK.'
    },
    status: {
      title: 'État du Service',
      description: 'Vérifiez en direct la disponibilité de la passerelle API, l’état de préparation de l’ingress et la latence des points de terminaison.'
    },
    support: {
      title: 'Support et Centre d’Aide',
      description: 'Obtenez une assistance technique et de facturation grâce au suivi par Request ID, à la documentation et à nos canaux de support.'
    },
    partners: {
      title: "Programme Partenaires & Revendeurs — Passerelle API IA Unifiée",
      description: "Devenez revendeur API IA, distributeur ou partenaire communautaire avec routage multi-modèles, supervision en direct, Zéro Rétention de Données et accompagnement dédié."
    },
    terms: {
      title: 'Conditions Générales et Accords Clients',
      description: 'Consultez les conditions générales d’utilisation, les règles d’usage acceptable et les accords légaux de la passerelle API.'
    },
    privacy: {
      title: 'Politique de Confidentialité et Zéro Rétention de Données',
      description: 'Découvrez notre engagement Zéro Rétention de Données pour vos prompts et complétions API, la journalisation minimale de facturation et vos droits RGPD.'
    },
    refundPolicy: {
      title: 'Politique de Remboursement',
      description: 'Règles transparentes de remboursement des crédits prépayés non utilisés, demande en libre-service, conditions d’éligibilité et délais.'
    },
    tokushoho: {
      title: 'Mentions Légales Commerciales Japon (Tokushoho)',
      description: 'Informations légales obligatoires pour les clients au Japon (Tokushoho) : opérateur, tarification, moyens de paiement, livraison et remboursements.'
    }
  },
  themeConfig: {
    title: 'Paramètres du thème',
    description: 'Personnalisez l’apparence, les couleurs, les bordures, la police et la disposition.',
    openSettings: 'Paramètres du thème',
    theme: 'Thème',
    appearance: 'Apparence',
    modes: {
      system: 'Système',
      light: 'Clair',
      dark: 'Sombre'
    },
    colorPreset: 'Palette de couleurs',
    presets: {
      default: 'Par défaut',
      anthropic: 'Anthropic',
      roseGarden: 'Jardin de roses',
      lakeView: 'Vue sur le lac',
      sunsetGlow: 'Coucher de soleil',
      forestWhisper: 'Forêt',
      oceanBreeze: 'Brise océane',
      lavenderDream: 'Lavande',
      neutral: 'Neutre'
    },
    radius: 'Rayon de bordure',
    radiusOptions: {
      none: '0',
      sm: 'SM',
      md: 'MD',
      lg: 'LG'
    },
    font: 'Police',
    fontOptions: {
      system: 'Système',
      sans: 'Sans',
      serif: 'Serif'
    },
    sidebarStyle: 'Style de barre latérale',
    sidebarVariants: {
      inset: 'Encastré',
      floating: 'Flottant',
      sidebar: 'Classique'
    },
    reset: 'Réinitialiser'
  },
  "auth": {
    "defaultSubtitle": "Passerelle unifiée d’API IA",
  },
  "commandPalette": {
    "placeholder": "Rechercher des pages, actions ou chemins…",
    "currentPage": "Page actuelle",
    "groups": {
      "recent": "Consultées récemment",
      "navigation": "Navigation",
      "admin": "Administration",
      "quickActions": "Actions rapides",
    },
    "actions": {
      "toggleTheme": "Basculer le thème clair / sombre",
      "toggleThemeDesc": "Passer rapidement entre le mode clair et le mode sombre",
      "focusSearch": "Activer la recherche de la page",
      "focusSearchDesc": "Accéder au champ de recherche de cette page",
    },
    "emptyHint": "Essayez un nom de page, un chemin ou un mot-clé (ex. clés, facturation, thème)",
    "clearSearch": "Effacer la recherche",
    "shortcuts": {
      "palette": "Palette",
      "theme": "Thème",
      "pageSearch": "Recherche page",
      "navigate": "Naviguer",
      "select": "Sélectionner",
      "close": "Fermer",
    },
  },
  commandMenu: {
    title: 'Menu de commandes',
    placeholder: 'Rechercher une page ou une commande...',
    empty: 'Aucun résultat trouvé.',
    groups: {
      navigation: 'Navigation',
      theme: 'Thème'
    },
    actions: {
      switchToLight: 'Passer en mode clair',
      switchToDark: 'Passer en mode sombre',
      switchToSystem: 'Suivre le thème du système',
      openThemeSettings: 'Ouvrir les paramètres du thème'
    },
    hints: {
      navigate: 'Naviguer',
      select: 'Sélectionner',
      close: 'Fermer'
    }
  },
  publicPortal: {
    nav: {
      quickstart: 'Démarrage rapide',
      download: 'Télécharger',
      serviceStatus: 'État du service',
      partners: "Partenaires",
      support: 'Support',
      terms: 'Conditions client',
      privacy: 'Politique de confidentialité',
      refundPolicy: 'Politique de remboursement',
      tokushoho: 'Mentions commerciales (Japon)'
    },
    quickstart: {
      documentTitle: 'Guide de démarrage rapide',
      eyebrow: 'Guide d’intégration',
      title: 'Des tarifs des modèles à votre première requête en streaming',
      subtitle: 'Suivez ces six étapes pour consulter les modèles et tarifs, créditer votre compte, créer une clé API, envoyer une requête en streaming et vérifier votre consommation avec un Request ID.',
      primaryCtaAuthenticated: 'Ouvrir la console',
      primaryCtaRegister: 'Créer un compte',
      primaryCtaLogin: 'Se connecter',
      secondaryCtaModels: 'Parcourir les modèles',
      secondaryCtaDocs: 'Lire la documentation',
      copyBaseUrl: 'Copier l’URL de base',
      baseUrlCopied: 'URL de base copiée',
      firstRequestTitle: 'Première requête en streaming',
      placeholdersHint: 'Variables : remplacez YOUR_API_KEY par votre clé console et MODEL_ID par un modèle disponible dans le catalogue. Aucun modèle ni tarif fictif n’est affiché.',
      stepsOutlineTitle: 'Étapes de démarrage',
      jumpToSnippet: 'Aller à l’exemple de requête',
      endpointsSummary: 'Points de terminaison compatibles : {openai} · {anthropic}',
      registrationDisabledBadge: 'Inscription fermée',
      paymentDisabledBadge: 'Code d’échange uniquement',
      stepShort: {
        pricing: 'Modèles et tarifs',
        account: 'Compte',
        payment: 'Solde et code',
        apiKey: 'Clé API',
        stream: 'Premier flux',
        usage: 'Usage et Request ID',
      },
      stepLabel: 'Étape {step}',
      steps: {
        pricing: {
          title: '1. Consulter les tarifs et le catalogue de modèles',
          description: 'Vérifiez les groupes disponibles, les modes de facturation (jeton, requête, image ou vidéo) et les prix avant d’envoyer du trafic.',
          actionModels: 'Ouvrir le catalogue',
          actionLoginModels: 'Se connecter pour voir les modèles',
          actionDocs: 'Ouvrir la doc',
          noteProtected: 'L’accès au catalogue de modèles nécessite une connexion sur cette instance.'
        },
        account: {
          title: '2. Créer un compte ou se connecter',
          description: 'Créez votre compte ou connectez-vous pour gérer clés, paiements et journaux d’utilisation. Consultez les accords configurés avant de continuer.',
          actionRegister: 'Créer un compte',
          actionLogin: 'Se connecter',
          actionConsole: 'Aller au tableau de bord',
          actionTerms: 'Conditions client',
          registrationClosedNote: 'L’inscription libre est actuellement fermée sur cette instance ; connectez-vous avec un compte existant.'
        },
        payment: {
          title: '3. Ajouter du solde ou activer un forfait',
          description: 'Rechargez votre solde ou souscrivez un forfait via les moyens de paiement configurés sur ce site.',
          actionPayment: 'Aller au paiement',
          actionRedeem: 'Utiliser un code',
          actionOrders: 'Voir mes commandes',
          noteRedeemOnly: 'Le paiement en ligne n’est pas activé sur cette instance. Utilisez un code ou contactez le support.'
        },
        apiKey: {
          title: '4. Créer une clé API',
          description: 'Générez une clé API dans votre console et sélectionnez le groupe incluant le modèle souhaité.',
          actionKeys: 'Créer une clé API',
          tip: 'Gardez vos clés API secrètes côté serveur ou localement. Créez des clés distinctes par application pour gérer quotas et révocations séparément.'
        },
        stream: {
          title: '5. Envoyer votre première requête en streaming',
          description: 'Configurez votre client compatible OpenAI ou Anthropic sur l’URL de base de la passerelle avec stream activé. Ajoutez -i à curl pour inspecter l’en-tête X-Client-Request-ID.',
          baseUrlLabel: 'URL de base de la passerelle',
          copySnippet: 'Copier l’exemple',
          copied: 'Copié',
          openaiTab: 'OpenAI Chat (Streaming)',
          anthropicTab: 'Anthropic Messages (Streaming)',
          curlNote: 'Remplacez YOUR_API_KEY par votre clé et MODEL_ID par un modèle disponible dans le catalogue.'
        },
        usage: {
          title: '6. Vérifier l’utilisation et copier votre Request ID',
          description: 'Ouvrez Utilisation dans la console pour vérifier jetons, latence et coût facturé. Copiez le Request ID enregistré sur n’importe quelle ligne pour le support.',
          actionUsage: 'Ouvrir les journaux d’utilisation',
          actionKeyUsage: 'Consultation publique de clé',
          actionSupport: 'Besoin d’aide ? Contacter le support',
          requestIdNote: 'Les requêtes HTTP standard renvoient X-Client-Request-ID et l’enregistrent dans Utilisation sous client:<X-Client-Request-ID>. Les sessions WebSocket ou tâches asynchrones peuvent enregistrer un identifiant dédié.'
        }
      },
      resourcesTitle: 'Ressources associées',
      resourcesSubtitle: 'Vérifiez l’état en direct de la passerelle, consultez les conditions configurées ou contactez le support avec un Request ID.'
    },
    status: {
      documentTitle: 'État du service',
      eyebrow: 'Sonde de disponibilité en direct',
      title: 'État du service',
      subtitle: 'Disponibilité en temps réel via /ingress-ready (HA) ou /api/v1/status (nœud d’entrée). Les éléments non observés figurent ci-dessous.',
      refresh: 'Vérifier maintenant',
      openExternalMonitor: 'Ouvrir le moniteur de statut en direct',
      checking: 'Vérification...',
      probeTarget: 'Point de contrôle',
      httpStatus: 'Statut HTTP',
      latency: 'Latence de sonde',
      lastChecked: 'Dernière vérification',
      notAvailable: 'N/D',
      scopeBadges: {
        haIngress: 'Ingress HA',
        nodeStatus: 'Nœud d’entrée seul'
      },
      states: {
        checking: {
          badge: 'Vérification',
          title: 'Vérification de la disponibilité en direct...',
          description: 'Test prioritaire sur /ingress-ready puis repli sur /api/v1/status.'
        },
        ready: {
          badge: 'Prêt'
        },
        readyIngress: {
          title: 'L’ingress HA est prêt',
          description: 'La passerelle HA a renvoyé HTTP 200 ("ready") sur /ingress-ready pour Admin, inférence standard et Responses.'
        },
        readyNode: {
          title: 'Le nœud d’entrée est prêt',
          description: 'Le nœud d’entrée a renvoyé HTTP 200 ("ready") sur /api/v1/status (dépendances locales du nœud uniquement).'
        },
        notReady: {
          badge: 'Indisponible'
        },
        notReadyIngress: {
          title: 'L’ingress HA est indisponible',
          description: 'La passerelle HA a renvoyé HTTP 503 ("unavailable") sur /ingress-ready.'
        },
        notReadyNode: {
          title: 'Le nœud d’entrée n’est pas prêt',
          description: 'Le nœud a renvoyé HTTP 503 ("not_ready") sur /api/v1/status (dépendances, maintenance ou drainage).'
        },
        unobserved: {
          badge: 'Non observé',
          title: 'Signal de disponibilité non observable publiquement',
          description: 'Ni /ingress-ready ni /api/v1/status n’a renvoyé un statut reconnu (dernier HTTP {status}).'
        },
        timeout: {
          badge: 'Délai dépassé',
          title: 'La vérification de disponibilité a expiré',
          description: 'Le navigateur n’a pas reçu de réponse à temps de /ingress-ready ou /api/v1/status. Vérifiez votre réseau ou réessayez.',
        },
        unreachable: {
          badge: 'Injoignable',
          title: 'Impossible de joindre les points d’état',
          description: 'La requête navigateur a échoué ou expiré (coupure réseau, blocage proxy ou panne).'
        }
      },
      fallbackTrace: '/ingress-ready vérifié (HTTP {ingressStatus}), bascule sur /api/v1/status',
      fallbackTraceError: '/ingress-ready inaccessible, bascule sur /api/v1/status',
      probeBreakdownTitle: 'Détail des sondes en direct',
      probeRows: {
        haIngressName: 'Disponibilité de la passerelle HA',
        nodeStatusName: 'État du nœud d’entrée actuel',
        notConfiguredFallback: 'Non configuré (HTTP {status}), bascule nœud',
        skippedCovered: 'Couvert par la passerelle HA',
        timeout: 'Délai dépassé',
        failed: 'Échec de connexion',
        unexpected: 'Réponse inattendue (HTTP {status})',
      },
      notObservedTag: 'Non observé',
      monitorAuthNote: 'Connexion requise pour ouvrir le moniteur de canaux',
      nextStepsTitle: 'Liens utiles',
      scopeTitle: 'Périmètre observé et non observé',
      observedTitle: 'Observé en temps réel',
      observedItems: {
        haIngress: 'Ingress HA (/ingress-ready) : contrôle sans cache couvrant Admin, inférence standard et Responses.',
        nodeStatus: 'État du nœud (/api/v1/status) : contrôle sans cache de la base de données, Redis et état du nœud d’entrée uniquement.'
      },
      unobservedTitle: 'Non observé sur cette page',
      unobservedItems: {
        history: 'Les taux de disponibilité historiques, SLA et historiques d’incidents ne sont pas enregistrés ni affichés ici.',
        upstreams: 'La santé individuelle des modèles ou fournisseurs tiers n’est pas mesurée ici.',
        regions: 'La latence multirégion et les quotas par compte ne sont pas observés ici.'
      },
      channelMonitorCta: 'Ouvrir le moniteur de canaux',
      modelPlazaCta: 'Voir les tarifs des modèles',
      liveChannelsTitle: 'État en direct des canaux et modèles',
      liveChannelsSubtitle: 'Des sondes actives surveillent la disponibilité, la latence et les 60 derniers contrôles des groupes publics et modèles principaux. Cliquez sur une ligne pour les détails.',
      observedChannels: 'Sondes des canaux et modèles : des vérifications actives suivent la connectivité, la latence et la disponibilité sur 7/15/30 jours des groupes publics.',
      supportCta: 'Signaler un problème avec un Request ID',
      quickstartCta: 'Retour au démarrage rapide'
    },
    support: {
      documentTitle: 'Support',
      eyebrow: 'Support client',
      title: 'Obtenir de l’aide et partager un Request ID',
      subtitle: 'Fournissez en priorité le Request ID copié depuis Utilisation ; en cas d’échec avant enregistrement, joignez X-Request-ID et X-Client-Request-ID.',
      contactTitle: 'Contact de support configuré',
      contactConfiguredHint: 'Fourni par la configuration de l’opérateur de ce site.',
      contactEmptyTitle: 'Aucun contact de support public n’est encore configuré',
      contactEmptyDescription: 'L’administrateur n’a pas encore publié de contact public (contact_info). Consultez les annonces de la console ou votre administrateur.',
      copyContact: 'Copier le contact',
      copied: 'Copié',
      requestIdTitle: 'Comment trouver et copier votre Request ID',
      requestIdSteps: {
        fromUsageTitle: 'Option 1 — Copier depuis la page Utilisation (Prioritaire)',
        fromUsageBody: 'Connectez-vous, ouvrez Utilisation, retrouvez l’appel et copiez le Request ID (généralement client:<X-Client-Request-ID> pour HTTP standard).',
        fromHeaderTitle: 'Option 2 — En cas d’échec, joindre X-Request-ID et X-Client-Request-ID',
        fromHeaderBody: 'Si la requête échoue avant d’apparaître dans Utilisation, fournissez les deux en-têtes HTTP X-Request-ID et X-Client-Request-ID.'
      },
      openUsageCta: 'Ouvrir Utilisation',
      openKeyUsageCta: 'Consultation publique de clé',
      openStatusCta: 'Voir l’état du service',
      helperTitle: 'Assistant de résumé pour le support',
      helperDescription: 'Collez un Request ID d’Utilisation (ou X-Request-ID et X-Client-Request-ID en cas d’échec), le modèle et une note pour copier un résumé.',
      requestIdInputLabel: 'Request ID Utilisation (ou X-Client-Request-ID / X-Request-ID)',
      requestIdInputPlaceholder: 'ex. client:550e8400-e29b-41d4-a716-446655440000',
      modelInputLabel: 'Modèle (facultatif)',
      modelInputPlaceholder: 'ex. gpt-4o / claude-sonnet-4-5',
      issueInputLabel: 'Que s’est-il passé ? (facultatif)',
      issueInputPlaceholder: 'Code HTTP, X-Request-ID (si échec), message d’erreur ou coupure',
      copySummary: 'Copier le résumé',
      summaryCopied: 'Résumé copié',
      channelsLabel: 'Canaux de contact disponibles',
      operatorNoteLabel: 'Note de l’opérateur',
      openLink: 'Ouvrir le lien',
      sendEmail: 'Envoyer un e-mail',
      selfServiceTitle: 'Outils en libre-service',
      openDocsCta: 'Ouvrir la documentation',
      openHelpCenterCta: 'Centre d’aide',
      copyValue: 'Copier',
      timeInputLabel: 'Heure de l’incident (optionnel)',
      timeInputPlaceholder: 'ex. 2026-12-01 14:30 UTC',
      fillCurrentTime: 'Heure actuelle',
      clearForm: 'Effacer',
      copyFailed: 'Échec de la copie — sélectionnez et copiez le texte manuellement',
      copyOnlyNote: 'Cet outil formate uniquement un résumé à copier : il ne crée aucun ticket et n’envoie aucun message automatiquement.',
      summaryPreviewLabel: 'Aperçu du résumé'
    },
    terms: {
      documentTitle: 'Conditions et accords client',
      eyebrow: 'Politiques et accords',
      title: 'Conditions d’utilisation',
      subtitle: 'Conditions juridiques contraignantes régissant votre accès et votre utilisation de {siteName}, incluant les règles d’usage, la facturation, la zéro conservation, les clauses de non-responsabilité et les sanctions.',
      updatedAt: 'Dernière mise à jour : {date}',
      openDocument: 'Lire le document',
      availableDocumentsTitle: 'Documents contractuels complets',
      summaryTitle: 'Engagement contractuel dès l’inscription ou l’appel API',
      summaryBody: 'En créant un compte, en vous connectant, en achetant des crédits prépayés ou un abonnement, ou en appelant un endpoint API de {siteName}, vous acceptez d’être juridiquement lié par les présentes Conditions d’utilisation ainsi que par notre Politique de confidentialité (ZDR) et notre Politique de remboursement.',
      sections: {
        serviceAccount: {
          title: '1. Périmètre du service et sécurité du compte',
          body: '{siteName} exploite une passerelle API d’IA commerciale offrant une compatibilité multiprotocole, un comptage en temps réel et des contrôles d’accès :',
          itemEligibility: 'Vous devez avoir au moins 18 ans (ou l’âge légal de la majorité dans votre juridiction) et disposer de l’autorité nécessaire pour engager votre entreprise si vous agissez au nom d’une entité morale.',
          itemSecurity: 'Vous êtes seul responsable de la protection de vos identifiants, de l’authentification à deux facteurs (TOTP/Passkeys) et de toutes les clés API émises sur votre compte, et devez révoquer sans délai toute clé compromise.'
        },
        usageRules: {
          title: '2. Règles d’utilisation du produit et conduites interdites',
          body: 'Tout trafic API acheminé via {siteName} doit demeurer strictement légal, sécurisé et conforme :',
          itemLawful: 'Utilisez le service uniquement à des fins commerciales, de recherche ou de développement logiciel licites, dans le respect des lois locales, internationales et des règles de contrôle des exportations.',
          itemNoAbuse: 'Il est strictement interdit de générer, diffuser ou faciliter tout contenu illégal, CSAM, violence extrême, terrorisme, logiciel malveillant, phishing, fraude, atteinte à la vie privée ou violation de propriété intellectuelle.',
          itemNoBypass: 'Ne contournez jamais les limites de débit, de concurrence, de dépenses, de quotas ou de facturation ; abstenez-vous de toute création de comptes multiples pour abuser des crédits d’essai, d’attaques DDoS, de tests d’intrusion non autorisés, de rétro-ingénierie ou de revente abusive d’identifiants.',
          itemUpstream: 'Toutes les requêtes API doivent également respecter les politiques d’utilisation acceptable et règles de sécurité des fournisseurs de modèles d’IA en amont.'
        },
        billingRefunds: {
          title: '3. Facturation, crédits prépayés et remboursements',
          body: '{siteName} assure une facturation transparente et un comptage en temps réel pour tous les modèles publiés :',
          itemPricing: 'Les tarifs par million de tokens (entrée, sortie, cache) et par requête sont publiés de manière transparente et débités automatiquement à l’exécution des requêtes.',
          itemPayment: 'Les paiements en ligne sont traités de manière sécurisée par des prestataires conformes PCI ou un Merchant of Record agréé ; les taxes applicables sont affichées lors du paiement et des reçus de paiement (Payment Receipts) téléchargeables sont disponibles dans votre espace.',
          itemRefunds: 'L’éligibilité au remboursement des crédits prépayés inutilisés et des doubles facturations est régie exclusivement par notre Politique de remboursement. Les crédits consommés, bonus promotionnels et montants liés à une infraction ne sont pas remboursables.',
          refundPolicyCta: 'Lire la Politique de remboursement complète'
        },
        privacyZdr: {
          title: '4. Confidentialité des données et zéro conservation (ZDR)',
          body: '{siteName} est conçu comme une passerelle API transparente respectueuse de la confidentialité :',
          itemZeroRetention: 'Les prompts API, instructions système, appels d’outils et réponses générées transitent uniquement en mémoire, ne sont jamais enregistrés dans des journaux persistants et ne servent jamais à l’entraînement de modèles d’IA.',
          itemMetadata: 'Seules des métadonnées techniques et de facturation minimales sans contenu (horodatage, modèle, nombre de tokens, montant USD, statut HTTP, Request ID et télémétrie de sécurité transitoire) sont enregistrées, avec export et suppression RGPD en libre-service depuis votre Profil.',
          privacyPolicyCta: 'Lire la Politique de confidentialité et ZDR complète'
        },
        disclaimers: {
          title: '5. Disponibilité, exclusions de garantie et limitation de responsabilité',
          body: 'Veuillez prendre connaissance des limites opérationnelles et de responsabilité applicables à {siteName} :',
          itemAsIs: 'La plateforme et ses API sont fournies strictement « EN L’ÉTAT » (AS IS) et « SELON DISPONIBILITÉ » (AS AVAILABLE), sans aucune garantie expresse, implicite ou légale de qualité marchande, d’adéquation à un usage particulier, d’absence de contrefaçon ou de continuité sans interruption.',
          itemAiOutput: 'Les modèles d’IA étant probabilistes, leurs réponses peuvent comporter des erreurs ou inexactitudes. Nous ne garantissons ni l’exactitude, ni la légalité, ni la pertinence des contenus générés ; vous devez les vérifier de manière indépendante avant tout usage en production ou en contexte médical, juridique ou financier.',
          itemUpstreamOutage: 'Nous déclinons toute responsabilité en cas de latence, limitation de débit, retrait de modèle, panne de fournisseur en amont, maintenance planifiée, incident réseau ou cas de force majeure hors de notre contrôle raisonnable.',
          itemLiabilityCap: 'Dans toute la mesure permise par la loi, nous excluons les dommages indirects, accessoires, consécutifs ou pertes de profits, et notre responsabilité totale cumulée ne dépassera pas les frais effectivement payés par vous au cours des 12 mois précédant la réclamation (ou 100 USD en l’absence de paiement), ou le minimum légal applicable.'
        },
        userBreach: {
          title: '6. Manquement de l’utilisateur, sanctions et indemnisation',
          body: 'Afin de préserver la sécurité de la plateforme et la conformité des paiements, {siteName} applique des mesures strictes en cas de manquement :',
          itemEnforcement: 'En cas de violation avérée ou raisonnablement suspectée des présentes Conditions, d’abus, d’activité illicite ou de fraude au paiement, nous pouvons immédiatement limiter le trafic, révoquer les clés API, geler les soldes sous enquête, ou suspendre/résilier votre compte sans préavis et sans remboursement des frais liés à l’infraction.',
          itemChargeback: 'Initier une contestation de paiement ou rétrofacturation (chargeback) non autorisée ou de mauvaise foi après consommation de crédits API constitue un manquement grave entraînant la suspension immédiate du compte, la révocation des clés, la récupération des crédits et la transmission des journaux d’usage et reçus aux réseaux de paiement.',
          itemAccountability: 'Vous assumez l’entière responsabilité juridique et financière de l’ensemble des requêtes API, contenus, applications aval et frais générés via votre compte et vos clés API.',
          itemIndemnification: 'Vous acceptez de défendre, d’indemniser et de dégager de toute responsabilité la plateforme, ses opérateurs et affiliés contre toute réclamation de tiers, amende réglementaire, pénalité de fournisseur en amont, dommage et frais juridiques raisonnables résultant de votre manquement, usage illicite ou contrefaçon.'
        },
        ipChanges: {
          title: '7. Propriété intellectuelle, modifications et résolution des litiges',
          body: 'Les droits de propriété, mises à jour contractuelles et procédures de litige de {siteName} s’appliquent comme suit :',
          itemOwnership: 'Vous conservez l’ensemble des droits sur vos prompts d’entrée et les sorties générées dans la limite permise par la loi et les conditions des fournisseurs en amont ; les logiciels, interfaces, marques et documentations de la plateforme demeurent la propriété exclusive de celle-ci et de ses concédants.',
          itemModifications: 'Toute modification substantielle fait l’objet d’un préavis via le site, par e-mail ou par mise à jour de la date d’effet ; la poursuite de l’accès ou des appels API vaut acceptation.',
          itemDisputes: 'Les parties s’engagent d’abord à rechercher une solution amiable de bonne foi via les canaux officiels de support avant toute procédure formelle conformément au droit applicable de la juridiction de l’opérateur.'
        }
      },
      contactNoteTitle: 'Des questions sur les conditions ou la facturation ?',
      contactNoteEmpty: 'Les coordonnées publiques de l’opérateur ne sont pas encore configurées.',
      corePoliciesTitle: 'Confidentialité et remboursements',
      privacyCardHint: 'Zéro conservation des données pour les prompts et réponses',
      refundCardHint: 'Éligibilité et remboursement en libre-service pour crédits inutilisés',
      backToQuickstart: 'Guide de démarrage rapide',
      goToSupport: 'Support',
      goToLogin: 'Se connecter'
    },
    privacy: {
      documentTitle: 'Politique de confidentialité et zéro conservation',
      eyebrow: 'Confidentialité et données',
      title: 'Politique de confidentialité et zéro conservation',
      subtitle: 'Comment {siteName} traite le trafic API, les métadonnées de facturation et les données de compte avec une stricte politique de zéro conservation des données d’inférence.',
      zdrHighlightTitle: 'Zéro conservation des données pour les prompts et réponses API',
      zdrHighlightBody: '{siteName} ne stocke pas vos prompts API, instructions système ou réponses de modèles dans des journaux persistants, et n’utilise jamais les données clients pour entraîner des modèles d’IA.',
      sections: {
        noStorage: {
          title: '1. Ce que nous ne stockons ni n’utilisons pour l’entraînement',
          body: '{siteName} fonctionne comme une passerelle API transparente axée sur la confidentialité des développeurs :',
          itemPrompts: 'Les prompts, messages de chat, appels d’outils et réponses générées transitent en mémoire puis sont immédiatement supprimés après livraison.',
          itemTraining: 'Les données d’inférence clients ne sont jamais conservées pour l’entraînement, l’affinage ou la création de jeux de données.',
          itemTransit: 'Tout le trafic API entre votre application, notre passerelle et les fournisseurs de modèles est chiffré en transit via TLS.'
        },
        metadataLogged: {
          title: '2. Métadonnées opérationnelles et de facturation enregistrées',
          body: 'Pour garantir une facturation exacte, la limitation de débit et le diagnostic, nous enregistrons uniquement des métadonnées minimales sans contenu :',
          itemUsage: 'Horodatage, ID de modèle, référence de clé API, compteurs de tokens (entrée/sortie/cache) et coût facturé en USD.',
          itemDiagnostics: 'Code HTTP, latence et Request ID traçable (X-Client-Request-ID / X-Request-ID) pour le support.',
          itemSecurity: 'Télémétrie IP temporaire et anti-abus nécessaire à la disponibilité de la passerelle et aux règles ACL.'
        },
        accountBilling: {
          title: '3. Informations de compte, facturation et paiement',
          body: 'Lorsque vous créez un compte ou rechargez votre solde sur {siteName}, nous conservons uniquement les informations nécessaires au service :',
          itemProfile: 'E-mail du compte, connexions d’authentification, profil de facturation optionnel (nom/société, adresse, pays, n° TVA) utilisé uniquement pour les reçus de paiement, et historique des commandes.',
          itemProcessors: 'Les numéros de carte et données de paiement sensibles sont traités directement par des prestataires certifiés PCI (Stripe, Airwallex, etc.) et ne sont jamais stockés sur nos serveurs.'
        },
        upstreamSecurity: {
          title: '4. Fournisseurs d’IA et contrôles de sécurité',
          body: 'Les requêtes acheminées par {siteName} sont transmises aux endpoints API commerciaux en amont. Protégez votre espace avec des clés API limitées, des plafonds de dépenses, la 2FA (TOTP) et les Passkeys.'
        },
        cookies: {
          title: '5. Cookies essentiels uniquement',
          body: '{siteName} utilise uniquement les cookies et stockages locaux strictement nécessaires à la session, la sécurité, le thème et la langue. Aucun traceur publicitaire tiers n’est utilisé.'
        },
        dataRights: {
          title: '6. Vos contrôles et droits RGPD en libre-service',
          body: 'Vous pouvez modifier ou effacer votre profil de facturation, révoquer vos clés API immédiatement ou contacter le support {siteName} pour toute question de confidentialité.',
          gdprSelfService: 'Conformément au RGPD, vous pouvez exporter une copie JSON de vos données de compte ou supprimer définitivement votre compte depuis votre Profil.',
          managePrivacyCta: 'Ouvrir les contrôles de confidentialité dans Profil'
        }
      },
      contactTitle: 'Questions sur la confidentialité et les données',
      discordSupport: 'Support Discord'
    },
    refundPolicy: {
      documentTitle: 'Politique de remboursement',
      eyebrow: 'Facturation et remboursements',
      title: 'Politique de remboursement',
      subtitle: 'Règles claires et transparentes concernant le remboursement des crédits inutilisés, les demandes en libre-service et les délais sur {siteName}.',
      summaryTitle: 'Remboursements équitables des crédits prépayés inutilisés',
      summaryBody: 'Les crédits prépayés non utilisés sur {siteName} sont éligibles au remboursement sur votre moyen de paiement d’origine via les canaux compatibles, avec estimation instantanée depuis Mes commandes.',
      sections: {
        eligibility: {
          title: '1. Cas éligibles au remboursement',
          body: 'Vous pouvez demander un remboursement dans les situations suivantes :',
          itemUnused: 'Crédits prépayés inutilisés issus de recharges complétées par un moyen éligible (comme Stripe).',
          itemDuplicate: 'Doubles débits accidentels ou écarts de facturation vérifiés.',
          itemPartial: 'Les remboursements partiels sont pris en charge lorsqu’une partie seulement du crédit a été consommée ; le devis reflète automatiquement le solde inutilisé.'
        },
        exclusions: {
          title: '2. Éléments non remboursables',
          itemConsumed: 'Crédits API déjà consommés par des requêtes de modèles et l’utilisation de tokens.',
          itemBonus: 'Crédits promotionnels, bonus de recharge, remises de parrainage et codes promo/bons échangés.',
          itemAbuse: 'Soldes de comptes suspendus pour fraude, abus de rétrofacturation ou violation des conditions client.'
        },
        selfService: {
          title: '3. Procédure de remboursement en libre-service',
          body: 'Les commandes de solde éligibles peuvent être remboursées directement depuis la console :',
          step1: 'Connectez-vous et ouvrez Mes commandes dans votre tableau de bord.',
          step2: 'Cliquez sur Demander un remboursement sur une commande éligible pour consulter le devis instantané.',
          step3: 'Indiquez un bref motif et confirmez. Le solde inutilisé est déduit et le remboursement est envoyé vers le moyen de paiement d’origine.'
        },
        processing: {
          title: '4. Délais de traitement et moyens de paiement',
          body: 'Les remboursements par carte/Stripe approuvés sont déclenchés immédiatement et apparaissent généralement sous 5 à 10 jours ouvrés selon votre banque. Les paiements en cryptomonnaie (USDT) ou manuels peuvent nécessiter une vérification du support.'
        },
        disputes: {
          title: '5. Questions et litiges de facturation',
          body: 'En cas de prélèvement inattendu ou de question sur une commande {siteName}, contactez d’abord notre support ou ouvrez un ticket avant de déposer une contestation bancaire.'
        }
      },
      openOrdersCta: 'Aller à Mes commandes',
      contactTitle: 'Support facturation et remboursements'
    },
    tokushoho: {
      documentTitle: 'Mentions légales commerciales (Japon)',
      eyebrow: 'Divulgation légale (Japon)',
      title: '特定商取引法に基づく表記',
      subtitle: 'Mentions commerciales légales pour les clients au Japon utilisant {siteName}.',
      fields: {
        seller: 'Opérateur',
        serviceName: 'Nom du service',
        address: 'Adresse commerciale',
        contact: 'Contact / Support',
        price: 'Tarifs',
        priceValue: 'Affichés en USD par modèle et forfait sur la Place des modèles et la page de recharge',
        additionalFees: 'Frais supplémentaires',
        additionalFeesValue: 'Les frais de connexion Internet sont à la charge du client ; les éventuels frais de paiement sont affichés avant validation.',
        paymentMethods: 'Moyens de paiement',
        paymentMethodsValue: 'Cartes bancaires (Stripe, dont Apple Pay / Google Pay / JCB si activés) et autres moyens affichés lors du paiement.',
        paymentTiming: 'Moment du paiement',
        paymentTimingValue: 'Prépaiement lors de la recharge ou souscription ; la recharge automatique débite sous le seuil configuré.',
        deliveryTiming: 'Livraison du service',
        deliveryTimingValue: 'Les crédits API et abonnements sont activés immédiatement après confirmation du paiement.',
        returns: 'Annulations et remboursements',
        returnsValue: 'Les crédits prépayés inutilisés peuvent être remboursés selon notre Politique de remboursement.',
        disclosedUponRequest: 'Communiquée sans délai sur demande via notre e-mail de support.',
        contactViaSupport: 'Veuillez nous contacter via la page Support.'
      }
    },
    partners: {
      documentTitle: "Programme Partenaires & Revendeurs",
      eyebrow: "Programme Partenaires & Revendeurs",
      title: "Développez votre activité API IA avec {siteName}",
      subtitle: "Nous collaborons avec les revendeurs d’API, opérateurs de relais, communautés de développeurs, studios SaaS IA et intégrateurs. Offrez un accès multi-modèles natif soutenu par une tarification transparente, une supervision en direct, le Zéro Rétention de Données (ZDR) et un support ingénierie direct.",
      applyTicketCta: "Postuler via ticket support",
      applyEmailCta: "Écrire à {email}",
      ticketSubject: "Demande de partenariat / revendeur",
      quickOverviewTitle: "Points forts du programme",
      highlights: {
        protocols: "Points de terminaison natifs compatibles OpenAI, Anthropic et Gemini",
        stability: "Supervision des canaux en direct et bascule multi-fournisseurs",
        privacy: "Zéro Rétention de Données (ZDR) strict sur les prompts et réponses",
        support: "Accompagnement commercial 1-à-1 et support technique par ticket"
      },
      tracksTitle: "Profils recherchés",
      tracksSubtitle: "Que vous exploitiez une distribution API, animiez une communauté technique ou livriez des solutions IA, nous adaptons l’intégration à votre modèle.",
      tracks: {
        resellers: {
          title: "Revendeurs API & opérateurs relais",
          description: "Connectez un approvisionnement multi-modèles fiable à votre plateforme avec un routage stable et une facturation claire."
        },
        creators: {
          title: "Communautés, créateurs & formateurs",
          description: "Recommandez une passerelle IA rapide aux communautés de développeurs, blogs techniques et formations."
        },
        studios: {
          title: "Studios d’applications IA & SaaS",
          description: "Alimentez vos projets clients et SaaS multi-locataires via une passerelle unique et des clés API cloisonnées."
        },
        integrators: {
          title: "Intégrateurs & agences",
          description: "Intégrez des modèles de texte, code, image et outils dans des workflows métier avec un appui technique réactif."
        }
      },
      advantagesTitle: "Pourquoi devenir partenaire de {siteName}",
      advantagesSubtitle: "Pensé pour la production, la clarté opérationnelle et la fidélisation durable de vos clients.",
      advantages: {
        unifiedApi: {
          title: "Compatibilité multi-modèles unifiée",
          description: "Accédez à Claude, GPT, DeepSeek, Gemini, GLM, Kimi et MiniMax via les protocoles natifs OpenAI et Anthropic — compatible avec Claude Code, Cursor, Cline, OpenCode et Codex CLI."
        },
        pricing: {
          title: "Tarification compétitive et transparente",
          description: "Grille publique par groupe de modèles et facturation à la requête en temps réel, sans frais cachés de plateforme."
        },
        monitoring: {
          title: "Santé des canaux visible en temps réel",
          description: "Page d’état en direct et bascule automatique pour garder une latence maîtrisée et simplifier le support."
        },
        privacy: {
          title: "Zéro Rétention de Données par défaut",
          description: "Passerelle transparente qui ne conserve ni n’entraîne jamais sur vos prompts ou complétions."
        },
        management: {
          title: "Clés cloisonnées et suivi précis",
          description: "Créez des clés par projet ou client, suivez les tokens en temps réel et facilitez votre rapprochement comptable."
        },
        engineeringSupport: {
          title: "Support technique avec Request ID",
          description: "Tickets en ligne enrichis du Request ID pour accélérer la mise en production et le diagnostic."
        }
      },
      benefitsTitle: "Avantages partenaires",
      benefitsSubtitle: "Les modalités sont définies en 1-à-1 selon votre activité et votre rythme de croissance.",
      benefits: {
        tailoredPlan: {
          title: "Dispositif sur mesure",
          description: "Cadre flexible de revente, distribution ou recommandation adapté à votre modèle et évolutif avec votre volume."
        },
        priorityRouting: {
          title: "Accompagnement à l’intégration",
          description: "Conseils sur le choix des groupes, la compatibilité protocolaire, le cache de prompts et la montée en charge."
        },
        transparentBilling: {
          title: "Visibilité complète en libre-service",
          description: "Journaux d’appels, historique de solde et facturation claire accessibles à tout moment dans la console."
        },
        enablement: {
          title: "Documentation développeur prête à l’emploi",
          description: "Réutilisez nos guides rapides, exemples SDK et catalogue public des modèles pour accompagner vos utilisateurs."
        }
      },
      processTitle: "Parcours d’intégration",
      processSubtitle: "Quatre étapes simples de la prise de contact jusqu’à la mise en production.",
      process: {
        step1: {
          title: "Soumettez votre demande",
          description: "Ouvrez un ticket pré-rempli ou écrivez à notre équipe commerciale en décrivant votre activité."
        },
        step2: {
          title: "Échange 1-à-1",
          description: "Nous validons ensemble vos modèles cibles, protocoles et modalités de partenariat."
        },
        step3: {
          title: "Tests et configuration",
          description: "Mise en place des clés et vérifications de streaming, cache de prompts et appels d’outils."
        },
        step4: {
          title: "Mise en ligne et suivi continu",
          description: "Déploiement en production avec supervision en continu et support technique dédié."
        }
      },
      contactTitle: "Prêt à rejoindre le programme ?",
      contactSubtitle: "Contactez l’équipe {siteName} via ticket support (le plus rapide) ou par e-mail professionnel.",
      ticketCardTitle: "Ticket support en ligne",
      ticketCardDescription: "Pré-remplit automatiquement l’objet de demande partenaire pour un suivi direct dans votre console.",
      emailCardTitle: "E-mail commercial",
      emailCardDescription: "Vous préférez l’e-mail ? Envoyez-nous votre présentation directement.",
      checklistTitle: "Informations utiles dans votre message",
      checklistHint: "Partager ces quatre éléments nous permet de vous répondre avec une proposition adaptée dès le premier échange :",
      copyTemplateCta: "Copier le modèle",
      checklist: {
        role: "Type de partenaire (revendeur, opérateur relais, communauté/créateur, studio SaaS ou intégrateur)",
        models: "Modèles et protocoles principaux souhaités (Claude, GPT, DeepSeek, Gemini, SDK OpenAI/Anthropic)",
        scenario: "Cas d’usage et public visé (outils de code, distribution API, SaaS, communauté, etc.)",
        contact: "Canal de contact préféré et fuseau horaire (e-mail, compte console, etc.)"
      },
      faqTitle: "Questions fréquentes",
      faq: {
        who: {
          question: "Qui peut candidater au programme partenaires ?",
          answer: "Les revendeurs API, plateformes relais, communautés de développeurs, créateurs techniques, studios SaaS IA et intégrateurs ayant une activité légitime."
        },
        protocols: {
          question: "Quels protocoles et outils sont pris en charge ?",
          answer: "API compatible OpenAI, Anthropic Messages natif et Gemini, parfaitement compatibles avec Claude Code, Cursor, Cline, Roo Code, OpenCode, Codex CLI et SDK personnalisés."
        },
        terms: {
          question: "Comment sont confirmées les conditions et modalités de règlement ?",
          answer: "Chaque partenaire ayant un modèle différent, nous convenons des modalités de coopération et de règlement en 1-à-1 après étude de votre demande."
        },
        privacy: {
          question: "Comment protégez-vous la confidentialité et la stabilité pour les clients finaux ?",
          answer: "Notre politique Zéro Rétention de Données (ZDR) garantit l’absence de stockage pour entraînement, complétée par la supervision en direct et le diagnostic par Request ID."
        }
      }
    }
  },
  blog: {
    title: 'Blog',
    description: 'Actualités produit, notes d’ingénierie IA, benchmarks et guides d’intégration de notre équipe.',
    readMore: 'Lire l’article',
    publishedAt: 'Publié le {date}',
    backToList: 'Retour au blog',
    onThisPage: 'Sur cette page',
    emptyTitle: 'Aucun article publié pour le moment',
    emptyDescription: 'Les articles publiés apparaîtront ici dès qu’ils seront disponibles.',
    emptyPageTitle: 'Aucun article sur cette page',
    backToFirstPage: 'Aller à la première page',
    notFoundTitle: 'Article introuvable',
    notFoundDescription: 'Cet article a peut-être été retiré, déplacé ou supprimé.',
    unavailableTitle: 'Blog indisponible',
    unavailableDescription: 'Le mode actuel du site restreint l’accès public aux articles du blog.',
    loadFailedTitle: 'Impossible de charger le blog',
    loadFailedDescription: 'Vérifiez votre connexion et réessayez.',
    retry: 'Réessayer',
    prevPage: 'Précédent',
    nextPage: 'Suivant',
    pageOf: 'Page {page} sur {total}',
    totalPosts: '{count} article | {count} articles',
    translation: {
      title: 'Traductions de l’article',
      hint: 'Bilibili Index-Translate traduit le titre, le résumé et le texte Markdown en arrière-plan et génère un lien par langue. Les traductions sont visibles dès que la version d’origine est publiée.',
      source: 'Langue d’origine',
      queue: 'Traduire la sélection',
      selectAll: 'Tout sélectionner',
      selectNone: 'Effacer la sélection',
      missing: 'Non traduit',
      queued: 'En attente',
      running: 'Traduction en cours',
      ready: 'Prêt à publier',
      live: 'Publié',
      stale: 'Original mis à jour',
      failed: 'Échec de la traduction',
      retrying: 'Nouvelle tentative en attente',
      open: 'Lire la traduction',
      statusFailed: 'Impossible de charger l’état des traductions.',
      queuedToast: 'Demande envoyée. Vous pouvez fermer l’éditeur.',
    },
    editorial: {
      mastheadLabel: 'Le blog',
      mastheadHeadline: 'Notes et sorties.',
      latestLabel: 'Dernier',
      subscribeRss: 'S’abonner par RSS',
      rssFeed: 'Flux RSS',
      coverStory: 'À la une',
      readStory: 'Lire l’article',
      moreStories: 'Autres articles',
      publishedLabel: 'Publié',
      readingLabel: 'Lecture',
      readingMinutes: '{minutes} min',
      copyLink: 'Copier le lien',
      copiedLink: 'Copié',
      allPosts: 'Tous les articles',
      keepReading: 'Continuer la lecture',
      backPagesDocsLabel: 'Documentation',
      backPagesDocsTitle: 'Guides, référence API et notes de configuration pour développer avec {siteName}.',
      backPagesDocsAction: 'Parcourir la documentation',
      backPagesSupportLabel: 'Support',
      backPagesSupportTitle: 'Questions, état du service et aide directe pour les équipes utilisant {siteName}.',
      backPagesSupportAction: 'Accéder au support',
      backPagesSubscribeLabel: 'S’abonner',
      backPagesSubscribeBody: 'Les nouveaux articles dès leur publication dans votre lecteur RSS. Sans compte ni newsletter.',
      backPagesQuickstartPrompt: 'Nouveau sur {siteName} ?',
      backPagesQuickstartAction: 'Lire le démarrage rapide'
    }
  },
  profile: {
    balanceNotify: {
      webhookUrl: 'URL d’alerte Webhook (Discord / Slack / JSON personnalisé)',
      webhookUrlHint: 'Endpoint HTTPS public optionnel recevant des alertes JSON compatibles Discord/Slack lorsque votre solde passe sous le seuil. Laissez vide pour désactiver.',
      webhookUrlPlaceholder: 'https://discord.com/api/webhooks/... ou https://hooks.slack.com/services/...',
      webhookUrlInvalid: 'Veuillez saisir une URL webhook http:// ou https:// valide.',
      webhookUrlTooLong: 'L’URL du webhook ne doit pas dépasser 500 caractères.',
      webhookSaved: 'URL d’alerte Webhook enregistrée',
      webhookCleared: 'URL d’alerte Webhook effacée',
      webhookTestButton: 'Envoyer une alerte test',
      webhookTesting: 'Envoi...',
      webhookTestSuccess: 'Alerte Webhook de test envoyée avec succès',
      webhookTestFailed: 'Échec de l’envoi de l’alerte Webhook de test'
    },
    gdpr: {
      title: 'Confidentialité et gestion des données (RGPD)',
      description: 'Téléchargez une copie JSON portable de vos données de compte ou supprimez définitivement votre compte.',
      exportTitle: 'Exporter mes données de compte',
      exportDescription: 'Télécharge une archive JSON contenant votre profil, facturation, identités liées, métadonnées masquées de clés API, commandes et équipes (sans mots de passe ni secrets).',
      exportButton: 'Exporter mes données (JSON)',
      exporting: 'Export en cours...',
      exportSuccess: 'Export des données téléchargé',
      deleteTitle: 'Supprimer le compte',
      deleteDescription: 'Désactive définitivement votre compte, révoque toutes les clés API et détache les cartes enregistrées. Action irréversible.',
      deleteButton: 'Supprimer le compte',
      deleteModalTitle: 'Supprimer définitivement votre compte',
      deleteWarning: 'Toutes vos clés API seront immédiatement révoquées, la carte de recharge automatique détachée et votre compte désactivé définitivement.',
      confirmEmailLabel: 'Saisissez votre e-mail de compte pour confirmer',
      confirmEmailPlaceholder: 'Saisissez votre adresse e-mail exacte',
      passwordLabel: 'Mot de passe actuel (optionnel pour comptes OAuth uniquement)',
      passwordPlaceholder: 'Saisissez votre mot de passe actuel',
      confirmDeleteButton: 'Confirmer la suppression',
      deleting: 'Suppression...',
      deleteSuccess: 'Votre compte a été supprimé',
      adminForbidden: 'Les comptes administrateur ne peuvent pas s’auto-supprimer.',
      teamOwnershipActive: 'Supprimez ou transférez vos équipes comptant d’autres membres actifs avant de supprimer votre compte.',
      emailMismatch: 'L’e-mail saisi ne correspond pas à votre compte.'
    },
    trialCredit: {
      claimableTitle: 'Crédit d’essai gratuit disponible',
      claimableDescription: 'Associez {providers} ci-dessous pour recevoir automatiquement jusqu’à ${amount} USD de crédit d’essai.',
      claimedBadge: 'Crédit d’essai reçu',
      claimedDescription: 'Vous avez reçu ${amount} USD de crédits d’essai sur ce compte.',
      allowedGroupsHint: 'Le crédit d’essai ne peut être utilisé que dans les groupes désignés : {groups}.'
    }
  },
  teams: {
    title: 'Espaces d’équipe',
    subtitle: 'Partagez un solde USD unique avec des plafonds par membre et un suivi transparent de l’utilisation.',
    createTeam: 'Créer une équipe',
    createModalTitle: 'Créer un espace d’équipe',
    createSuccess: 'Espace d’équipe créé',
    teamName: 'Nom de l’équipe',
    teamNamePlaceholder: 'ex. Acme AI Engineering',
    monthlyBudget: 'Budget mensuel de l’équipe (USD)',
    monthlyBudgetHint: 'Objectif mensuel optionnel en USD (0 = illimité).',
    unlimited: 'Illimité',
    sharedBalance: 'Solde partagé',
    membersCount: '{count} membres',
    empty: {
      title: 'Collaborez autour d’un solde USD partagé',
      description: 'Créez un espace d’équipe léger pour émettre des clés API financées par un solde central avec plafonds individuels et suivi des économies.',
      featurePool: 'Un solde USD partagé débité directement du compte propriétaire',
      featureCaps: 'Plafonds de dépense USD par membre appliqués sur chaque clé d’équipe',
      featureUsage: 'Requêtes, tokens, coût facturé et économies par membre',
      cta: 'Créer votre première équipe'
    },
    roles: {
      owner: 'Propriétaire',
      admin: 'Admin',
      member: 'Membre'
    },
    tabs: {
      members: 'Membres et invitations',
      keys: 'Clés API d’équipe',
      usage: 'Utilisation et économies'
    },
    settings: {
      button: 'Paramètres d’équipe',
      title: 'Paramètres d’équipe',
      saveSuccess: 'Paramètres d’équipe enregistrés',
      dangerTitle: 'Zone de danger',
      dangerDesc: 'Supprimer cette équipe révoque définitivement toutes ses clés API et invitations en attente. L’historique d’usage est conservé.',
      deleteButton: 'Supprimer l’équipe',
      deleteConfirm: 'Supprimer « {name} » ? Toutes les clés API de cette équipe seront immédiatement révoquées.',
      deleteSuccess: 'Équipe supprimée'
    },
    members: {
      title: 'Membres de l’équipe',
      member: 'Membre',
      role: 'Rôle',
      budgetLimit: 'Plafond (USD)',
      joinedAt: 'Rejoint le',
      actions: 'Actions',
      editBudget: 'Modifier le membre',
      updateSuccess: 'Membre mis à jour',
      remove: 'Retirer',
      removeConfirm: 'Retirer {name} de cette équipe ? Ses clés API d’équipe seront révoquées.',
      removeSuccess: 'Membre retiré de l’équipe',
      leave: 'Quitter l’équipe',
      leaveConfirm: 'Quitter « {name} » ? Vos clés API pour cette équipe seront révoquées.',
      leaveSuccess: 'Vous avez quitté l’équipe',
      you: 'Vous'
    },
    invites: {
      title: 'Inviter un membre',
      email: 'E-mail du collaborateur',
      emailPlaceholder: "teammate{'@'}company.com",
      role: 'Rôle',
      budgetLimit: 'Plafond du membre (USD)',
      budgetLimitHint: '0 = illimité dans la limite du solde d’équipe',
      send: 'Créer un lien d’invitation',
      createdSuccess: 'Invitation créée — copiez et partagez le lien',
      pendingTitle: 'Invitations en attente',
      empty: 'Aucune invitation en attente.',
      expiresAt: 'Expire le {date}',
      copyLink: 'Copier le lien',
      linkCopied: 'Lien d’invitation copié',
      revoke: 'Révoquer',
      revokedSuccess: 'Invitation révoquée'
    },
    keys: {
      title: 'Clés API d’équipe',
      description: 'Les clés d’équipe débitent le solde partagé tout en respectant le plafond USD de chaque membre.',
      create: 'Créer une clé d’équipe',
      createModalTitle: 'Créer une clé API d’équipe',
      name: 'Nom de la clé',
      namePlaceholder: 'ex. Claude Code - Frontend',
      group: 'Groupe de modèles',
      groupPlaceholder: 'Sélectionner un groupe (optionnel)',
      member: 'Attribuer au membre',
      quota: 'Plafond de la clé (USD)',
      quotaHint: '0 = illimité (ou dans la limite du plafond du membre).',
      quotaExceedsMemberCap: 'Le plafond de la clé ne peut pas dépasser le budget du membre (${limit}).',
      keyColumn: 'Clé API',
      ownerColumn: 'Membre',
      spendColumn: 'Dépensé / Plafond',
      statusColumn: 'Statut',
      empty: 'Aucune clé API d’équipe pour le moment.',
      copyKey: 'Copier la clé',
      copied: 'Copiée',
      revoke: 'Révoquer',
      revokeConfirm: 'Révoquer la clé « {name} » ? Les requêtes utilisant cette clé échoueront immédiatement.',
      createdSuccess: 'Clé API d’équipe créée',
      revokedSuccess: 'Clé API d’équipe révoquée'
    },
    usage: {
      title: 'Utilisation et économies par membre',
      description: 'Suivez les dépenses API, tokens consommés et économies par rapport aux tarifs officiels.',
      member: 'Membre',
      requests: 'Requêtes',
      tokens: 'Tokens',
      billedCost: 'Coût facturé',
      savedCost: 'Économisé vs officiel',
      budgetUsage: 'Utilisation du budget',
      empty: 'Aucune utilisation enregistrée pour cette équipe.',
      totalBilled: 'Total facturé',
      totalSaved: 'Total économisé',
      totalRequests: 'Total requêtes'
    },
    invitePage: {
      title: 'Invitation d’équipe',
      subtitle: 'Vérifiez les informations ci-dessous pour accepter l’invitation et rejoindre l’équipe.',
      invitedTo: 'Invité dans l’espace',
      roleLabel: 'Rôle attribué',
      budgetLabel: 'Votre plafond',
      inviterLabel: 'Invité par',
      invitedEmailLabel: 'E-mail invité',
      expiresLabel: 'Expire le',
      acceptButton: 'Accepter et rejoindre',
      accepting: 'Adhésion...',
      acceptSuccess: 'Bienvenue dans {name} !',
      goToTeams: 'Aller aux Équipes',
      invalidTitle: 'Invitation indisponible',
      wrongEmailHint: 'Assurez-vous d’être connecté avec l’adresse e-mail exacte de l’invitation.',
      statusExpired: 'Cette invitation a expiré.',
      statusRevoked: 'Cette invitation a été révoquée.',
      statusAccepted: 'Cette invitation a déjà été acceptée.'
    }
  },
  admin: {
    accounts: {
      deepSeekTemperatureCompat: 'Compatibilité temperature DeepSeek (proxy Bailian)',
      deepSeekTemperatureCompatHint: 'À activer uniquement pour les proxies qui relaient vers Bailian. Pour les requêtes DeepSeek, les valeurs inférieures à 0 deviennent 0 et celles supérieures ou égales à 2 deviennent 1,99. Laissez désactivé pour transmettre temperature sans modification.'
    },
    groups: {
      translationSettings: {
        title: 'Paramètres du moteur de traduction',
        description: 'Choisissez le fournisseur de traduction (Bilibili Index-Translate ou API compatible OpenAI) partagé entre Groupes, Blog et Documentation.'
      },
      batchTranslate: {
        button: 'Traduction par lot',
        title: 'Traduction automatique par lot des groupes',
        description: 'Complète automatiquement les traductions manquantes des noms et descriptions de groupes avec le fournisseur configuré.',
        targetLocales: 'Langues cibles',
        selectAll: 'Tout sélectionner',
        clearSelection: 'Effacer',
        overwriteLabel: 'Écraser les traductions existantes',
        overwriteHint: 'Désactivé par défaut afin de conserver les traductions existantes et ne remplir que les champs manquants.',
        start: 'Lancer la traduction par lot',
        running: 'Traduction...',
        progressCurrent: 'Traduction de « {name} » ({current}/{total})...',
        summaryTitle: 'Résumé de la traduction par lot',
        summaryTotal: '{total} groupe(s) traité(s)',
        statTranslated: 'Traduits',
        statSkipped: 'Ignorés',
        statFailed: 'Échecs',
        errorsTitle: 'Groupes en échec',
        completedSuccess: 'Traduction par lot terminée : {translated} traduits, {skipped} ignorés.',
        completedWithErrors: 'Traduction par lot terminée avec erreurs : {translated} traduits, {skipped} ignorés, {failed} en échec.',
        failed: 'Échec de la traduction par lot. Vérifiez les paramètres du fournisseur et réessayez.'
      },
      limitHours: '{hours} h',
      subscription: {
        windowHours: 'Fenêtre glissante de rafale (heures)',
        windowHoursHint: 'Définir sur 0 pour désactiver. Exemple : 5 h applique un plafond glissant sur 5 heures (0 à 168 heures).',
        windowOff: 'Désactivé',
        windowHoursOption: '{hours} h',
        windowHoursInvalid: 'Le nombre d’heures de la fenêtre glissante doit être un entier entre 0 et 168',
        windowLimit: 'Plafond de fenêtre glissante (USD)',
        windowLimitHint: 'Dépense maximale autorisée par fenêtre glissante de {hours} heures. Laissez vide pour aucune limite.',
        allowBalanceOverflow: 'Autoriser la consommation supplémentaire (débordement sur solde)',
        allowBalanceOverflowHint: 'Lorsqu’un quota d’abonnement est atteint, les utilisateurs ayant activé la consommation supplémentaire sont automatiquement facturés sur leur solde prépayé au lieu de recevoir une erreur HTTP 429.',
        extraUsageBadge: 'Conso. supp.'
      },
      explicitPricing: {
        deepseekToolsTitle: 'Tarification des outils DeepSeek',
        deepseekToolsHint: 'Couvre les endpoints Search, Fetch, OCR, TTS et ASR. Laissez vide pour les tarifs de base officiels ; 0 signifie gratuit. Un champ Fetch vide hérite du prix de base Search. Applique par défaut le multiplicateur effectif du groupe/utilisateur (hors tarif de pointe), ou activez un multiplicateur indépendant pour les outils.',
        deepseekToolsEnableHint: "Sélectionnez les outils autonomes DeepSeek activés pour ce groupe. Les outils désactivés sont masqués du catalogue de modèles et bloqués sur /v1/tools/*.",
        deepseekToolsSelectAll: "Tout sélectionner",
        deepseekToolsDisableAll: "Tout désactiver",
        deepseekToolsAllDisabledNotice: "Tous les outils autonomes DeepSeek sont désactivés pour ce groupe. Ils n’apparaîtront pas dans le catalogue et les appels /v1/tools/* renverront 403.",
        deepseekToolPreviewDisabled: "Désactivé",
        toolRateIndependent: 'Utiliser un multiplicateur d’outil indépendant',
        toolRateMultiplier: 'Multiplicateur d’outil indépendant',
        deepseekSearchPricePer1k: 'Prix de base Search pour 1 000 appels',
        deepseekSearchPricePlaceholder: 'Par défaut 5',
        deepseekFetchPricePer1k: 'Prix de base Fetch pour 1 000 appels',
        deepseekFetchPricePlaceholder: 'Hérite de Search (ou 5)',
        ocrPricePer1kPages: 'Prix de base OCR pour 1 000 pages',
        ocrPricePlaceholder: 'Par défaut 1,5',
        deepseekTtsPerMillionChars: 'Prix de base TTS pour 1M caractères',
        deepseekTtsPlaceholder: 'Par défaut 300 (3 pour 10 000 caractères)',
        deepseekAsrPerHour: 'Prix de base ASR par heure',
        deepseekAsrPlaceholder: 'Par défaut 0,78',
        deepseekToolPreviewTitle: 'Aperçu du prix unitaire effectif ({multiplier}x)',
        deepseekToolPreviewFree: 'Gratuit',
        deepseekToolPreviewInherited: 'Hérite de Search',
        deepseekToolPreviewDefault: 'Par défaut',
        invalidDeepseekToolPrice: 'Les tarifs des outils DeepSeek et le multiplicateur indépendant doivent être des nombres positifs ou nuls. Laissez vide pour les tarifs par défaut.',
        searchProviderBaseUrl: 'URL de base dédiée Search/Fetch',
        searchProviderBaseUrlPlaceholder: 'Vide utilise l’URL de base du compte modèle',
        searchProviderApiKey: 'Clé API dédiée Search/Fetch',
        searchProviderApiKeyPlaceholder: 'Vide conserve la clé actuelle ; jamais renvoyée',
        searchProviderApiKeyConfigured: 'Une clé est configurée. Laissez vide pour la conserver.',
        searchProviderApiKeyClear: 'Effacer la clé de recherche enregistrée'
      }
    },
    subscriptions: {
      window: 'Fenêtre glissante',
      windowHoursLabel: '{hours}h',
      resetQuotaSelectWindows: "Sélectionnez les fenêtres de quota à réinitialiser pour '{user}' :",
      resetRollingWindow: 'Réinitialiser la fenêtre glissante',
      resetRollingWindowHours: 'Réinitialiser la fenêtre glissante ({hours} h)',
      resetQuotaSelectAtLeastOne: 'Sélectionnez au moins une fenêtre de quota à réinitialiser',
      resetQuotaHint: 'L’utilisation des fenêtres sélectionnées sera remise à zéro et leurs compteurs redémarrés.',
      extraUsageOn: 'Conso. supp. : ACTIVE',
      extraUsageOff: 'Conso. supp. : INACTIVE',
      autoRenewWaffo: 'Renouv. auto : Waffo',
      autoRenewWaffoPastDue: 'Waffo : Impayé',
      autoRenewWaffoCanceling: 'Waffo : Résiliation prévue',
      autoRenewWaffoCanceled: 'Waffo : Résilié',
      autoRenewWallet: 'Renouv. auto : Solde/Carte',
      autoRenewFailed: 'Échec renouv. ({count})'
    },
    channels: {
      form: {
        defaultPrices: 'Tarifs par défaut (appliqués si aucun palier ne correspond)'
      }
    },
    settings: {
      emailProvider: {
        label: "Fournisseur d'e-mails",
        smtp: 'SMTP',
        resend: 'Resend (HTTP API)',
        smtpHint: 'Envoyez des e-mails via un serveur SMTP standard.',
        resendHint: "Envoyez des e-mails via l'API HTTP de Resend sans ouvrir de ports SMTP."
      },
      resend: {
        title: 'Paramètres Resend',
        description: "Configurez l'API HTTP de Resend pour l'envoi d'e-mails transactionnels",
        apiKey: 'Clé API Resend',
        apiKeyPlaceholder: 're_xxxxxxxxx',
        apiKeyConfiguredPlaceholder: 'Configurée (laisser vide pour conserver)',
        apiKeyHint: 'Créez une clé API dans votre tableau de bord Resend :',
        apiKeyConfiguredHint: 'Clé API configurée. Laissez vide pour conserver la valeur actuelle ou gérez vos clés dans',
        apiKeysLink: 'Resend API Keys',
        fromEmail: "E-mail d'expéditeur",
        fromEmailPlaceholder: "noreply{'@'}mail.yourdomain.com",
        fromEmailHint: "Utilisez une adresse d'un domaine vérifié (ex. noreply{'@'}mail.yourdomain.com) ou onboarding{'@'}resend.dev pour les tests en bac à sable.",
        fromName: "Nom de l'expéditeur",
        fromNamePlaceholder: 'Sub2API',
        fromNameHint: "Nom d'affichage facultatif présenté aux destinataires.",
        replyTo: 'E-mail de réponse (Reply-To)',
        replyToPlaceholder: "support{'@'}yourdomain.com",
        replyToHint: 'Adresse facultative recevant les réponses aux e-mails système.',
        connectionSuccess: 'Connexion à l’API Resend vérifiée',
        failedToTest: 'Échec de la vérification de la connexion à l’API Resend',
        broadcastSectionTitle: 'Diffusions et isolation par sous-domaine (Facultatif)',
        broadcastSectionDescription: "Utilisez un sous-domaine dédié (ex. news{'@'}news.yourdomain.com) pour les diffusions clients afin que les désinscriptions ou rebonds n’affectent jamais vos e-mails transactionnels. Laissez vide pour réutiliser l’adresse d’expéditeur ci-dessus.",
        openBroadcastsLink: 'Ouvrir les diffusions clients',
        broadcastFromEmail: "E-mail d'expéditeur des diffusions",
        broadcastFromEmailPlaceholder: "news{'@'}news.yourdomain.com",
        broadcastFromEmailHint: "Adresse dédiée facultative (ex. news{'@'}news.yourdomain.com). Utilise l’e-mail d’expéditeur ci-dessus si laissé vide.",
        broadcastFromName: "Nom d'expéditeur des diffusions",
        broadcastFromNamePlaceholder: 'Actualités Sub2API',
        broadcastFromNameHint: "Nom d'affichage facultatif pour les diffusions. Utilise le nom d’expéditeur ou du site par défaut.",
        broadcastReplyTo: 'E-mail de réponse des diffusions (Reply-To)',
        broadcastReplyToPlaceholder: "hello{'@'}yourdomain.com",
        broadcastReplyToHint: 'Adresse de réponse facultative pour les diffusions. Utilise l’adresse Reply-To ci-dessus si laissé vide.'
      },
      testEmail: {
        descriptionResend: "Envoyez un e-mail de test via Resend pour vérifier votre clé API et les paramètres d'expéditeur"
      },
      payment: {
        providerWaffo: 'Waffo Pancake (MoR)',
        field_taxCategory: 'Catégorie fiscale',
        field_environment: 'Environnement',
        field_allowPromotionCodes: 'Autoriser les codes promotionnels',
        field_webhookPublicKey: 'Clé publique Webhook',
        field_waffoMerchantIdHint: 'Merchant ID depuis le tableau de bord Waffo (par exemple MER_xxx).',
        field_waffoStoreIdHint: 'Store ID depuis le tableau de bord Waffo (par exemple STO_xxx).',
        field_waffoPrivateKeyHint: "Clé privée RSA marchand (PEM ou Base64 PKCS#8/PKCS#1) utilisée pour signer les requêtes API Waffo. Laissez vide lors de la modification pour conserver la clé enregistrée.",
        field_waffoProductIdHint: "Product ID Waffo facultatif (par exemple PROD_xxx). Laissez vide pour laisser le backend créer ou réutiliser automatiquement un produit à prix dynamique.",
        field_waffoTaxCategoryHint: 'Catégorie fiscale utilisée pour le calcul mondial des taxes MoR de Waffo (par défaut : saas).',
        field_waffoEnvironmentHint: "Sélectionnez auto pour suivre l'URL de base de l'API Waffo, ou forcez le mode prod / test.",
        field_waffoAllowPromotionCodesHint: 'Indique si les utilisateurs peuvent saisir des codes promotionnels Waffo sur la page de paiement hébergée (par défaut : false).',
        field_waffoWebhookPublicKeyHint: "Clé publique RSA Waffo facultative (PEM ou Base64) pour vérifier les signatures webhook. Laissez vide pour utiliser la clé publique intégrée de l'environnement actif.",
        field_waffoApiBaseHint: "URL de base de l'API Waffo Pancake. Par défaut : https://api.waffo.ai.",
        waffoWebhookHint: "Configurez l'URL suivante comme point de terminaison Webhook dans le tableau de bord Waffo afin de créditer automatiquement les commandes payées :",
        waffoGuideSummary: 'Acceptez les paiements internationaux via la page de paiement hébergée Waffo Pancake avec gestion fiscale Merchant of Record (MoR).',
        waffoGuideStep1: 'Saisissez votre Merchant ID, votre Store ID et votre clé privée RSA depuis le tableau de bord Waffo.',
        waffoGuideStep2: "Ajoutez l'URL Webhook ci-dessous dans le tableau de bord Waffo (et collez éventuellement une clé publique Webhook personnalisée).",
        waffoGuideStep3: 'Choisissez le mode fenêtre contextuelle ou redirection pour le paiement hébergé ; les commandes sont créditées dès réception du webhook vérifié.',
        waffoGuideNote: 'Waffo Pancake agit en tant que Merchant of Record (MoR). Les remboursements automatiques par API sont désactivés ici ; veuillez traiter les remboursements directement dans le tableau de bord Waffo.',
        waffoRefundDisabledNote: 'Les remboursements MoR Waffo Pancake doivent être effectués dans le tableau de bord Waffo ; les options de remboursement automatique sont désactivées.',
      }
    },
    emailBroadcasts: {
      title: 'Diffusions e-mail',
      description: 'Synchronisez vos segments clients et envoyez vos lancements de modèles, mises à jour produit et annonces via Resend Broadcasts.',
      actions: {
        emailSettings: 'Paramètres e-mail',
        openResendDashboard: 'Ouvrir le tableau Resend',
        refresh: 'Actualiser',
        newBroadcast: 'Nouvelle diffusion',
      },
      status: {
        fromLabel: 'Expéditeur des diffusions',
        replyToLabel: 'Répondre à',
        notConfigured: 'Non configuré',
        dedicatedDomainBadge: 'Domaine de diffusion dédié',
        subdomainTipBadge: 'Conseil d’isolation',
        subdomainTipHint: "Même expéditeur que les e-mails transactionnels. Configurez un sous-domaine dédié (ex. news{'@'}news.yourdomain.com) dans les paramètres e-mail pour préserver votre délivrabilité.",
        unsubscribedBadge: '{count} désinscrits',
      },
      alerts: {
        notConfiguredTitle: 'Clé API Resend non configurée',
        notConfiguredDesc: 'Configurez votre clé API Resend et un domaine vérifié dans les paramètres e-mail avant de synchroniser des contacts ou d’envoyer des diffusions.',
        goToSettings: 'Aller aux paramètres e-mail',
        fullAccessTitle: 'Clé API Resend Full Access requise',
        fullAccessDesc: 'Les diffusions, segments et contacts Resend nécessitent une clé API Full Access (les clés d’envoi seul ne suffisent pas). Créez une clé Full Access dans Resend et mettez-la à jour dans les paramètres.',
        openResendApiKeys: 'Ouvrir Resend API Keys',
      },
      tabs: {
        broadcasts: 'Diffusions',
        directBatch: 'Envoi direct par lots',
        segmentsSync: 'Segments et synchronisation',
      },
      table: {
        name: 'Campagne',
        subject: 'Objet',
        segment: 'Segment',
        status: 'Statut',
        time: 'Planifié / Envoyé',
        actions: 'Actions',
        untitled: 'Diffusion sans titre',
        sentAt: 'Envoyé',
        scheduledAt: 'Planifié',
        createdAt: 'Créé',
        emptyTitle: 'Aucune diffusion e-mail',
        emptyDesc: 'Synchronisez un segment client et créez votre première campagne de diffusion.',
        viewDetail: 'Voir',
        sendNow: 'Envoyer',
        schedule: 'Planifier',
        delete: 'Supprimer',
      },
      broadcastStatuses: {
        draft: 'Brouillon',
        queued: 'En file',
        sending: 'Envoi en cours',
        sent: 'Envoyé',
        scheduled: 'Planifié',
        cancelled: 'Annulé',
      },
      composer: {
        title: 'Nouvelle diffusion e-mail',
        starterTemplates: 'Modèles rapides',
        templates: {
          model_launch: 'Lancement de nouveau modèle',
          product_update: 'Mise à jour produit',
          promo_offer: 'Offre spéciale / Bonus recharge',
        },
        nameLabel: 'Nom de campagne',
        namePlaceholder: 'ex. Lancement modèles T2',
        segmentLabel: 'Segment cible',
        segmentPlaceholder: 'Sélectionnez un segment Resend',
        noSegmentsHint: 'Aucun segment trouvé.',
        manageSegmentsLink: 'Créer ou synchroniser un segment',
        subjectLabel: 'Objet',
        subjectPlaceholder: "Saisissez l'objet de l'e-mail",
        previewTextLabel: "Texte d'aperçu",
        previewTextPlaceholder: 'Court extrait visible dans la boîte de réception (facultatif)',
        senderOverridesToggle: "Surcharge de l'expéditeur (Facultatif)",
        fromEmailLabel: "E-mail d'expéditeur personnalisé",
        fromNameLabel: "Nom d'expéditeur personnalisé",
        replyToLabel: 'Reply-To personnalisé',
        htmlContentLabel: 'Contenu HTML',
        htmlPlaceholder: "Collez ou rédigez le HTML responsive de l'e-mail...",
        viewSplit: 'Partagé',
        viewHtml: 'HTML',
        viewPreview: 'Aperçu',
        mergeTagsLabel: 'Insérer une balise',
        mergeTagFirstNameTitle: 'Insérer le prénom du destinataire avec valeur par défaut',
        mergeTagUnsubscribeTitle: 'Insérer le lien de désinscription en un clic Resend',
        previewHeading: 'Aperçu en direct isolé',
        complianceNote: 'Les en-têtes List-Unsubscribe et un pied de page de désinscription en un clic sont automatiquement garantis sur chaque diffusion.',
        testPreviewLabel: 'Envoyer un aperçu test',
        testPreviewPlaceholder: "admin{'@'}yourdomain.com",
        sendTestPreview: 'Envoyer le test',
        sendingTest: 'Envoi du test...',
        scheduleAtLabel: "Date et heure d'envoi planifié",
        saveDraft: 'Enregistrer le brouillon',
        scheduleSend: 'Planifier',
        sendNow: 'Envoyer maintenant',
        saving: 'Enregistrement...',
        sending: 'Envoi...',
        validationRequired: 'Sélectionnez un segment cible et renseignez l’objet ainsi que le contenu HTML.',
        validationTestEmail: 'Veuillez saisir une adresse e-mail valide pour le test.',
        validationScheduleTime: 'Veuillez choisir une date et une heure valides pour la planification.',
      },
      detail: {
        title: 'Détails de la diffusion',
        from: 'Expéditeur',
        replyTo: 'Répondre à',
        segment: 'Segment',
        status: 'Statut',
        subject: 'Objet',
        previewText: "Texte d'aperçu",
        createdAt: 'Créé le',
        scheduledAt: 'Planifié pour',
        sentAt: 'Envoyé le',
        htmlPreview: 'Aperçu HTML isolé',
      },
      confirmSend: {
        title: 'Confirmer l’envoi de la diffusion',
        message: 'Cette diffusion sera immédiatement mise en file pour tous les contacts abonnés du segment sélectionné.',
        segmentLabel: 'Segment cible',
        subjectLabel: 'Objet',
        confirmButton: 'Confirmer et envoyer',
      },
      scheduleDialog: {
        title: 'Planifier la diffusion',
        message: 'Choisissez la date et l’heure auxquelles Resend doit envoyer ce brouillon.',
        datetimeLabel: "Heure d'envoi",
        confirmButton: 'Planifier la diffusion',
      },
      confirmDeleteBroadcast: {
        title: 'Supprimer la diffusion',
        message: 'Voulez-vous vraiment supprimer la diffusion « {name} » ? Cette action est irréversible.',
      },
      segments: {
        title: 'Segments Resend',
        description: "Gérez les segments d'audience enregistrés dans votre compte Resend.",
        createPlaceholder: 'Nom du nouveau segment (ex. Développeurs actifs)',
        createButton: 'Créer un segment',
        emptyTitle: 'Aucun segment',
        emptyDesc: 'Créez un segment ici ou créez-en un directement lors de la synchronisation.',
        copyId: "Copier l'ID",
        copiedId: 'Copié',
        createdAt: 'Créé',
        delete: 'Supprimer le segment',
        confirmDeleteTitle: 'Supprimer le segment',
        confirmDeleteMessage: 'Supprimer le segment « {name} » de Resend ? Les contacts restent dans Resend mais sont dissociés de ce segment.',
      },
      sync: {
        title: 'Synchroniser les clients Sub2API vers un segment',
        description: 'Filtrez les utilisateurs actifs Sub2API et synchronisez-les dans un segment Resend pour vos diffusions.',
        targetSegmentLabel: 'Segment cible',
        modeExisting: 'Segment existant',
        modeCreateNew: 'Créer un segment',
        newSegmentNamePlaceholder: 'ex. Clients payants',
        audienceFilterLabel: "Filtre d'audience",
        filters: {
          all_active: 'Tous les utilisateurs actifs',
          positive_balance: 'Clients payants / Solde positif',
          group: 'Groupe spécifique',
          recent_active: 'Actifs récemment',
        },
        groupLabel: 'Groupe cible',
        groupPlaceholder: 'Sélectionner un groupe',
        daysLabel: 'Actifs au cours des',
        daysUnit: 'jours',
        limitLabel: 'Plafond de contacts',
        limitHint: 'Limite de sécurité par synchronisation (1 à 5 000).',
        previewButton: 'Prévisualiser les utilisateurs',
        previewing: 'Prévisualisation...',
        syncButton: 'Synchroniser vers Resend',
        syncing: 'Synchronisation...',
        unsubscribeNote: 'Les contacts déjà désinscrits dans Resend sont strictement préservés et ne seront jamais réabonnés.',
        previewMatchedCount: '{count} utilisateurs correspondants trouvés',
        previewSampleLabel: "Exemples d'adresses :",
        freeTierWarning: 'Dépasse la limite gratuite Resend ({limit} contacts)',
        resultTitle: 'Résumé de synchronisation — {segment}',
        metrics: {
          totalMatched: 'Correspondances',
          created: 'Créés',
          linkedExisting: 'Existants liés',
          preservedUnsubscribed: 'Désinscrits préservés',
          skippedInvalid: 'Invalides ignorés',
          failed: 'Échecs',
        },
        errorsTitle: 'Erreurs partielles de synchronisation (masquées) :',
        validationTarget: 'Sélectionnez un segment existant ou saisissez le nom d’un nouveau segment.',
        validationGroup: 'Sélectionnez un groupe pour ce filtre.',
        statusRunning: 'Synchronisation en arrière-plan',
        statusCompleted: 'Terminé',
        statusFailed: 'Échec',
        statusCancelled: 'Annulé',
        progressLabel: '{processed} / {total} traités',
        cancelButton: 'Annuler la synchronisation',
        cancelling: 'Annulation...',
        backgroundHint: 'La synchronisation s’exécute de manière asynchrone en arrière-plan. Vous pouvez actualiser ou quitter cette page sans l’interrompre.',
      },
      directBatch: {
        bannerTitle: 'Aucun contact Resend consommé — Resend Batch API',
        bannerDesc: 'Envoie les e-mails directement aux utilisateurs Sub2API filtrés par lots de 100 via votre quota d\'envoi, en contournant la limite de 1 000 contacts. Chaque e-mail inclut un lien et en-tête RFC 8058 de désinscription en un clic.',
        audienceTitle: '1. Audience cible',
        audienceDesc: 'Filtrez les utilisateurs actifs directement depuis la base de données. Les adresses désinscrites sont exclues automatiquement.',
        limitLabel: 'Plafond d\'envoi',
        limitHint: 'Limite de sécurité par exécution (1 à 50 000 destinataires).',
        previewButton: 'Prévisualiser les destinataires',
        previewing: 'Calcul en cours...',
        previewSummary: '{eligible} destinataires éligibles · {batches} lots ({batchSize}/lot)',
        previewSkippedUnsub: '{count} désinscrits ignorés',
        previewSkippedInvalid: '{count} invalides ignorés',
        composerTitle: '2. Rédiger et lancer l\'envoi par lots',
        composerDesc: 'Prend en charge le prénom et le lien de désinscription en un clic. Envoyez un test avant de lancer l\'envoi.',
        launchButton: 'Lancer l\'envoi direct par lots',
        launching: 'Démarrage...',
        validationRequired: 'Veuillez renseigner l\'objet et le contenu HTML avant l\'envoi.',
        confirmTitle: 'Confirmer l\'envoi direct par lots',
        confirmMessage: 'Une tâche en arrière-plan va envoyer les e-mails via Resend Batch API (0 contact utilisé).',
        confirmAudienceLabel: 'Filtre d\'audience',
        confirmEstimatedLabel: 'Destinataires estimés',
        confirmSubjectLabel: 'Objet',
        confirmButton: 'Confirmer et lancer',
        progressTitle: 'Progression de l\'envoi par lots',
        progressBatches: 'Lots {completed} / {total}',
        backgroundHint: 'L\'envoi par lots s\'exécute sur le serveur en arrière-plan. Vous pouvez quitter ou actualiser cette page.',
        cancelButton: 'Annuler l\'envoi',
        cancelling: 'Annulation...',
        metrics: {
          totalMatched: 'Destinataires',
          sent: 'Envoyés',
          failed: 'Échoués',
          skippedUnsubscribed: 'Désinscrits ignorés',
          skippedInvalid: 'Invalides ignorés',
          batches: 'Lots',
        },
        historyTitle: 'Envois directs récents',
        historyEmpty: 'Aucun envoi direct enregistré dans cette session serveur.',
        historyColumns: {
          campaign: 'Campagne / Objet',
          audience: 'Audience',
          progress: 'Envoyés',
          status: 'Statut',
          startedAt: 'Démarré',
        },
        statusRunning: 'Envoi en arrière-plan',
        statusCompleted: 'Terminé',
        statusFailed: 'Échec',
        statusCancelled: 'Annulé',
        errorsTitle: 'Erreurs de lot (masquées) :',
      },
      toasts: {
        loadFailed: "Échec de l'appel à l'API Resend Broadcasts",
        broadcastCreatedDraft: 'Diffusion enregistrée en brouillon',
        broadcastSent: 'Diffusion mise en file pour envoi',
        broadcastScheduled: 'Diffusion planifiée avec succès',
        broadcastDeleted: 'Diffusion supprimée',
        testSent: 'Aperçu test envoyé à {email} (ID : {id})',
        segmentCreated: 'Segment « {name} » créé',
        segmentDeleted: 'Segment supprimé',
        syncCompleted: 'Synchronisation terminée ({created} créés, {linked} liés)',
        syncStarted: 'Synchronisation en arrière-plan lancée ({total} correspondants)',
        syncCancelled: 'Synchronisation des contacts annulée',
        directBatchStarted: 'Envoi direct démarré ({total} destinataires en {batches} lots)',
        directBatchCompleted: 'Envoi direct terminé ({sent} envoyés, {failed} échoués)',
        directBatchCancelled: 'Envoi direct annulé',
        directBatchEmpty: 'Aucun destinataire éligible pour ce filtre',
      },
    }
  },
  keys: {
    title: 'Clés API'
  },
  planOps: {
    tags: {
      recommended: 'Recommandé',
      popular: 'Populaire',
      new: 'Nouveau'
    }
  },
  availableChannels: {
    pricing: {
      videoPrice: 'Tarif vidéo',
      unitPerSecond: '/ seconde'
    }
  },
  payment: {
    methods: {
      bepusdt_local: 'USDT on-chain',
      waffo: 'Waffo Pancake'
    },
    qr: {
      cryptoTitle: 'Paiement USDT / USDC',
      cryptoHint: 'Scannez avec votre portefeuille crypto ou ouvrez la page de paiement',
      renderFailed: 'Impossible de générer le code QR.',
      openHere: 'Ouvrir la page de paiement'
    },
    errors: {
      USDT_NETWORK_REQUIRED: 'Sélectionnez un réseau USDT avant de créer la commande.',
      USDT_UNAVAILABLE: 'Le paiement USDT intégré est actuellement indisponible pour ce réseau.'
    },
    planCard: {
      windowLimit: 'Fenêtre de rafale',
      extraUsageSupported: 'Conso. supp. prise en charge',
      waffoAutoRenew: 'Renouvellement auto Waffo'
    },
    admin: {
      windowLimit: 'Fenêtre de rafale',
      extraUsage: 'Conso. supp.',
      extraUsageSupported: 'Prise en charge',
      extraUsageDisabled: 'Désactivée',
      waffoProductId: 'ID produit abonnement Waffo (optionnel)',
      waffoProductIdPlaceholder: 'PRD_... (laisser vide pour un paiement unique)',
      waffoProductIdHint: 'Lorsqu’il est renseigné, le paiement Waffo utilise ce produit d’abonnement récurrent Waffo Pancake et renouvelle automatiquement à chaque cycle.'
    }
  },
  subscriptionProgress: {
    windowShort: '{hours}h'
  },
  userSubscriptions: {
    rollingWindow: 'Fenêtre glissante ({hours} h)',
    extraUsageTitle: 'Consommation supplémentaire (débordement sur solde)',
    extraUsageDesc: 'Lorsque votre plafond d’abonnement est atteint, les requêtes sont automatiquement facturées sur votre solde prépayé au lieu de renvoyer HTTP 429.',
    extraUsageOn: 'Activée',
    extraUsageOff: 'Désactivée',
    extraUsageEnabled: 'Consommation supplémentaire activée — les requêtes hors quota seront facturées sur votre solde',
    extraUsageDisabled: 'Consommation supplémentaire désactivée',
    extraUsageUpdateFailed: 'Échec de la mise à jour de la consommation supplémentaire',
    autoRenewTitle: 'Renouvellement automatique',
    autoRenewOn: 'Activé',
    autoRenewOff: 'Désactivé',
    autoRenewWalletDesc: 'Renouvelle automatiquement avant expiration en utilisant d’abord votre solde prépayé, ou votre carte enregistrée si le solde est insuffisant.',
    autoRenewWaffoActive: 'Renouvellement auto Waffo',
    autoRenewWaffoPastDue: 'Paiement en retard',
    autoRenewWaffoCanceling: 'Résiliation en fin de période',
    autoRenewWaffoDesc: 'Cet abonnement est facturé automatiquement par Waffo. Gérez votre moyen de paiement ou résiliez depuis le portail client Waffo.',
    manageInWaffoPortal: 'Gérer sur le portail Waffo',
    autoRenewPlanLabel: 'Offre de renouvellement',
    autoRenewEnabled: 'Renouvellement automatique activé',
    autoRenewDisabled: 'Renouvellement automatique désactivé',
    autoRenewUpdateFailed: 'Échec de la mise à jour du renouvellement automatique',
    waffoPortalOpenFailed: 'Impossible d’ouvrir le portail de facturation Waffo',
    autoRenewLastError: 'Dernière erreur de renouvellement : {error}'
  },
  usdt: {
    network: 'Réseau',
    scan: 'Scannez avec votre portefeuille ou copiez cette adresse',
    copy: 'Copier l’adresse',
    status: {
      disabled: 'Désactivé',
      healthy: 'Opérationnel',
      error: 'Erreur'
    },
    admin: {
      confirm: 'Nécessite {count} confirmations de bloc',
      block: 'Bloc vérifié',
      saved: 'Paramètres USDT enregistrés',
      error: 'Échec du chargement ou de l’enregistrement des paramètres USDT'
    },
    local: {
      title: 'Paiement BEpusdt intégré',
      intro: 'Recevez des USDT pour les recharges et abonnements sur une adresse fixe. Aucune caisse externe, clé privée ni phrase de récupération n’est requise.',
      key: 'Configurez la même TOTP_ENCRYPTION_KEY persistante sur tous les nœuds pour chiffrer les identifiants du point de terminaison.',
      watching: 'Vérification de {count} commandes',
      enable: 'Accepter les nouvelles commandes',
      contract: 'Contrat du jeton',
      solid: 'Seuls les transferts réussis dans les blocs solidifiés sont acceptés',
      receive: 'Adresse de réception dédiée',
      keep: 'Point de terminaison chiffré enregistré. Laissez vide pour le conserver.',
      tronKey: 'Facultatif. Saisissez-la à nouveau lors du changement de point de terminaison.',
      hint: 'Enregistrez un réseau à la fois. La désactivation poursuit la vérification des paiements en cours. Changez l’adresse une fois les vérifications terminées. Utilisez une API mainnet prenant en charge les requêtes d’événements.',
      securityWarning: 'Mode lecture seule : saisissez uniquement une adresse publique de réception. Ne collez jamais de clé privée, de phrase secrète ou de mnémonique, et ne réutilisez pas cette adresse dans un autre système d’encaissement ou de balayage automatique.',
      approve: 'J’ai vérifié l’adresse mainnet, je fais confiance à ce nœud et j’utilise cette adresse exclusivement pour cet encaissement, hors balayages automatiques.',
      save: 'Enregistrer les paramètres réseau',
      before: '1 USDT équivaut à 1 $. Une fraction unique inférieure à 0,01 USDT est ajoutée pour le rapprochement et n’est pas créditée. Utilisez un portefeuille prenant en charge six décimales.',
      exact: 'Montant exact à recevoir, fraction de rapprochement incluse',
      copyAmount: 'Copier le montant exact',
      instruction: 'Envoyez des USDT uniquement sur {network}. Le QR ne contient que l’adresse. Envoyez le montant exact en un seul transfert, frais en sus. Les montants fractionnés ou inexacts ne peuvent pas être crédités automatiquement.',
      confirmed: 'Transfert confirmé. Votre commande est en cours de traitement. Ne renvoyez pas de fonds.',
      review: 'Échec de l’exécution de la commande. Contactez le support avec votre numéro de commande et le hash de transaction. Ne renvoyez pas de fonds.',
      waiting: 'En attente de confirmation. Après l’envoi, n’annulez pas et ne payez pas à nouveau. Les vérifications continuent même si vous quittez cette page.',
      expired: 'Ne transférez plus maintenant. Les paiements minés avant expiration restent vérifiés. Consultez Mes commandes pour le résultat.',
      resume: 'Voir le code QR',
      unavailable: 'Cette commande est terminée ou indisponible. Vérifiez Mes commandes avant de payer.',
      errors: {
        USDT_BAD_ADDRESS: 'Vérifiez l’adresse de réception mainnet et sa somme de contrôle.',
        USDT_PROBE_FAILED: 'Vérifiez le mainnet, les identifiants du nœud et l’autorisation d’interroger les événements de transfert.',
        USDT_NODE_REQUIRED: 'Indiquez le point de terminaison HTTPS ainsi que sa clé API.',
        USDT_NODE_INVALID: 'Utilisez un point de terminaison HTTPS mainnet valide.',
        USDT_CONFIG_CHANGED: 'La configuration a changé. Actualisez puis réessayez.',
        USDT_IN_FLIGHT: 'Attendez la fin de toutes les vérifications sur l’ancienne adresse.',
        USDT_ADDRESS_CONFLICT: 'Choisissez une adresse distincte du portefeuille de dépôt direct.',
        USDT_KEY_REQUIRED: 'Configurez une TOTP_ENCRYPTION_KEY persistante.',
        USDT_NETWORK_REQUIRED: 'Sélectionnez un réseau USDT avant de créer la commande.',
        USDT_UNAVAILABLE: 'Le paiement USDT intégré est actuellement indisponible pour ce réseau.'
      }
    }
  },
  festival
}
