// Public-facing German. Untranslated admin screens fall back to English.
import festival from './festival/de'

export default {
  publicSite: {
    nav: {
      homeLabel: '{siteName} Startseite',
      mainNavigation: 'Hauptnavigation',
      console: 'Konsole',
      models: 'Modelle',
      subscriptions: 'Abos',
      quickStart: 'Schnellstart',
      helpCenter: 'Hilfecenter',
      apiDocs: 'API-Dokumentation',
      enterConsole: 'Konsole öffnen',
      login: 'Anmelden',
      register: 'Registrieren',
      lightMode: 'Zum hellen Design wechseln',
      darkMode: 'Zum dunklen Design wechseln',
      openNavigation: 'Navigation öffnen',
      closeNavigation: 'Navigation schließen',
      switchLanguage: 'Sprache ändern: {language}'
    },
    footer: {
      subtitle: 'Verbinden Sie KI-Modelle über eine einheitliche API mit Schlüsselverwaltung und Nutzungsverfolgung für Entwickler und Teams.',
      help: 'Hilfe',
      platform: 'Plattform',
      agreements: 'Rechtliches',
      contact: 'Kontakt',
      usage: 'Nutzung prüfen',
      copyright: '© {year} {siteName}. Alle Rechte vorbehalten.',
      notice: 'Nutzen Sie KI-Dienste verantwortungsvoll und beachten Sie geltendes Recht sowie die Nutzungsbedingungen.'
    },
    auth: {
      thirdPartyTitle: 'Mit einem anderen Konto fortfahren',
      thirdPartyHint: 'Sichere Anmeldung über Ihren Anbieter',
      welcomeDescription: 'Ein Konto für Ihren KI-Arbeitsbereich. Verwalten Sie Schlüssel, prüfen Sie die Nutzung und verbinden Sie mehrere Modelle.',
      recoveryTitle: 'Kontozugang wiederherstellen',
      recoveryDescription: 'Bestätigen Sie Ihre Identität über Ihre verknüpfte E-Mail-Adresse und legen Sie ein neues Passwort fest.',
      passwordTab: 'Passwort',
      passkeyTab: 'Passkey',
      loginMethod: 'Anmeldemethode wählen',
      passkeyDescription: 'Melden Sie sich mit einem verknüpften Passkey per Fingerabdruck, Gesichtserkennung oder Gerätesperre an.',
      registrationClosed: 'Registrierung geschlossen',
      securityHint: 'Schützen Sie Ihr Konto und Ihre Zugangsdaten',
      loginEyebrow: 'ANMELDEN',
      registerEyebrow: 'REGISTRIEREN',
      recoveryEyebrow: 'PASSWORT ZURÜCKSETZEN',
      or: 'oder',
      hidePassword: 'Passwort ausblenden',
      showPassword: 'Passwort anzeigen',
      loginHeading: 'Auf Ihr Konto zugreifen',
      loginSocialSubtitle: 'Wählen Sie ein Drittanbieterkonto oder melden Sie sich mit E-Mail und Passwort an.',
      loginEmailSubtitle: 'Mit E-Mail-Adresse und Passwort anmelden.',
      loginSubmit: 'Anmelden',
      registerHeading: 'Konto erstellen',
      registerSocialSubtitle: 'Wählen Sie ein Drittanbieterkonto oder registrieren Sie sich per E-Mail.',
      registerEmailSubtitle: 'Erstellen Sie Ihr Konto mit Ihrer E-Mail-Adresse.',
      registerOAuthOnlySubtitle: 'Registrieren Sie sich über einen aktivierten Drittanbieter-Login.',
      registerOAuthOnlyNotice: 'Die direkte Registrierung mit E-Mail und Passwort ist deaktiviert. Bitte wählen Sie einen Drittanbieter, um Ihr Konto zu erstellen.',
      registerOAuthOnlyNoProviders: 'Die Registrierung ausschließlich über Drittanbieter ist aktiviert, aber derzeit ist kein Anbieter verfügbar. Bitte wenden Sie sich an den Administrator.',
      registerSubmit: 'Konto erstellen',
      forgotHeading: 'Passwort wiederherstellen',
      forgotSubtitle: 'Verwenden Sie die mit Ihrem Konto verknüpfte E-Mail-Adresse zum Zurücksetzen.',
      forgotSubmit: 'Link zum Zurücksetzen senden'
    },
    market: {
      home: 'Startseite',
      heading: 'Modellmarkt',
      homeTitle: 'Eine API für zahlreiche KI-Modelle',
      explore: 'Modelle entdecken',
      featured: 'Ausgewählte Modelle',
      featuredDescription: 'Vergleichen Sie Modelle und Preise über verfügbare Gruppen hinweg.',
      overview: 'Modelle nach Anbieter',
      overviewDescription: 'Durchsuchen Sie die im Katalog vertretenen Anbieter.',
      availableModels: 'Verfügbare Modelle',
      providers: 'Anbieter',
      groups: 'Verfügbare Gruppen',
      search: 'Modelle, Anbieter oder Gruppen suchen',
      type: 'Abrechnungsart',
      allTypes: 'Alle Arten',
      text: 'Token',
      images: 'Bild',
      video: 'Video',
      sort: 'Sortierung',
      defaultSort: 'Gruppenrate',
      latest: 'Zuletzt hinzugefügt',
      byName: 'Modellname',
      byInputPrice: 'Günstigster Input-Preis',
      byOutputPrice: 'Günstigster Output-Preis',
      bySavings: 'Höchste Ersparnis',
      input: 'Eingabepreis',
      output: 'Ausgabepreis',
      cache: 'Cache-Lesepreis',
      billing: 'Abrechnungsmodus',
      details: 'Details anzeigen',
      priceNote: 'Die Karten zeigen Basispreise der genannten Gruppe. Öffnen Sie die Details für weitere Gruppen und vollständige Preisregeln.',
      offerCount: '{count} Gruppenangebote',
      comparisonPriceNote: 'Angezeigte Preise gelten für Standardzeiten. Wählen Sie ein Modell für vollständige Preisregeln.',
      unitPrice: 'Einzelpreis',
      originalPrice: 'Grundpreis',
      discountedPrice: 'Rabattpreis',
      appliedPrice: 'Ihr Preis',
      scrollPrices: 'Seitlich scrollen für alle Preise'
    },
    modelDetail: {
      provider: 'Anbieter',
      availableGroups: 'Verfügbare Gruppen',
      apiDescription: 'Kopieren Sie Modell-ID und Endpunkt, um Ihren Client zu verbinden.',
      overviewTitle: 'Modellübersicht',
      overviewIntro: 'Wählen Sie eine Gruppe, um Preise und Abrechnungsregeln einzusehen.',
      pricingSummary: 'Basispreise',
      pricingSummaryHint: 'Basispreise der gewählten Gruppe zu Standardzeiten. Vollständige Regeln siehe unten.',
      fullPricing: 'Vollständige Abrechnungsregeln',
      pricingUnavailable: 'Preise nicht verfügbar',
      perMillionTokens: '/ 1 Mio. Tokens',
      requestUnitPrice: 'Preis pro Anfrage',
      groupInformation: 'Gruppeninformationen',
      overview: 'Übersicht',
      performance: 'Leistung',
      api: 'API',
      apiBase: 'API-Basis-URL',
      modelId: 'Modell-ID',
      dynamicBilling: 'Dynamische Preise',
      copy: '{item} kopieren'
    },
    modelPage: {
      breadcrumbLabel: 'Brotkrumen-Navigation',
      breadcrumbPricing: 'KI-Modellpreise',
      heading: '{model} API-Preise & Gateway',
      saveVsOfficial: '{percent}% günstiger als offiziell',
      seoTitle: '{model} API-Preise',
      seoTitleWithSavings: '{model} API-Preise — {percent}% günstiger als offiziell',
      seoDescription: 'Nutzen Sie {model} ({provider}) über ein einheitliches API-Gateway mit transparenten Token-Preisen, Live-Latenzmetriken und sofortigen API-Schlüsseln.',
      seoDescriptionWithPrice: 'Nutzen Sie {model} ({provider}) ab {input}/1M Input- & {output}/1M Output-Tokens über ein einheitliches API-Gateway mit Live-TTFT/TPS und Zero Data Retention.',
      seoDescriptionWithSavings: 'Nutzen Sie {model} ({provider}) und sparen Sie {percent}% gegenüber offiziellen Preisen — ab {input}/1M Input- & {output}/1M Output-Tokens.',
      subtitle: 'Vergleichen Sie offizielle und rabattierte {provider}-Preise, Routing-Gruppen, Live-Latenzdaten und sofort nutzbare API-Konfigurationen für {model}.',
      ctaPlayground: 'Im Playground testen',
      ctaGetKey: 'API-Schlüssel erstellen',
      ctaQuickstart: 'Schnellstart-Anleitung',
      pricingSectionTitle: 'Preise & Gruppenangebote',
      offersTableTitle: 'Alle verfügbaren Gruppenangebote',
      offersTableHint: 'Vergleichen Sie effektive Preise aller Routing-Gruppen mit {model}.',
      performanceSectionTitle: 'Live-Leistung & Verfügbarkeit',
      apiSectionTitle: 'Schnelle API-Einrichtung',
      apiSectionSubtitle: 'Tragen Sie diese Gateway-Basis-URL und Modell-ID direkt in OpenAI SDK, Anthropic SDK, Claude Code, Codex CLI oder Cursor ein.',
      curlExampleLabel: 'cURL-Beispiel',
      copyCurl: 'cURL kopieren',
      relatedTitle: 'Ähnliche KI-Modelle',
      relatedSubtitle: 'Vergleichen Sie Preise und Live-Leistung weiterer Modelle auf {siteName}.',
      notFoundTitle: 'Modell nicht gefunden',
      notFoundDescription: '„{model}“ wurde im öffentlichen Modellkatalog nicht gefunden. Es wurde möglicherweise umbenannt, eingestellt oder erfordert eine Anmeldung.',
      backToCatalog: 'Alle KI-Modelle durchsuchen',
      backToHome: 'Zur Startseite',
      loadErrorTitle: 'Modellpreise konnten nicht geladen werden',
      loadErrorDescription: 'Der Modellkatalog ist derzeit nicht erreichbar. Bitte versuchen Sie es erneut.',
      pageLink: 'Preisseite',
      openDedicatedPage: 'Eigene Preisseite für {model} öffnen'
    },
    performance: {
      range: 'Zeitraum',
      ranges: {
        '24h': 'Letzte 24 Stunden',
        '7d': 'Letzte 7 Tage',
        '30d': 'Letzte 30 Tage'
      },
      autoRefresh: 'Auto-Aktualisierung',
      refresh: 'Jetzt aktualisieren',
      updatedAt: 'Aktualisiert um {time}',
      allGroups: 'Alle Gruppen',
      group: 'Gruppe',
      tps: 'TPS',
      tpsHint: 'Ausgabe-Tokens pro Sekunde',
      averageLatency: 'Durchschnittliche Latenz',
      latencyHint: 'Vom Anfragestart bis zur vollständigen Antwort',
      successRate: 'Erfolgsquote',
      successRateHint: 'Im gewählten Zeitraum und in der Gruppe',
      averageTtft: 'Durchschnittliche Zeit bis zum ersten Token',
      groupTitle: 'Leistung nach Gruppe',
      groupDescription: 'Durchschnittliche Latenz, TTFT, TPS und Erfolgsquote',
      latencyTitle: 'Latenzverlauf ({range})',
      latencyDescription: 'Durchschnittliche Zeit bis zum ersten Token',
      availabilityTitle: 'Verfügbarkeit ({range})',
      availabilityDescription: 'Die Erfolgsquote schließt im Monitor ignorierte Fehler aus und berücksichtigt das aktuelle Zeitfenster.',
      incidents: '{count} betroffene Zeitfenster',
      failures: '{count} fehlgeschlagene Anfragen',
      abnormal: 'Betroffenes Zeitfenster',
      noData: 'Keine Daten',
      loading: 'Leistungsdaten werden geladen…',
      loadError: 'Leistungsdaten konnten nicht geladen werden',
      retry: 'Erneut versuchen'
    },
    models: {
      filter: 'Filtern',
      searchLabel: 'Modelle suchen',
      searchPlaceholder: 'Modelle suchen...',
      title: 'Modelle',
      subtitle: 'Entdecken, vergleichen und wählen Sie das passende KI-Modell',
      priceDescription: 'Preishinweise',
      allProviders: 'Alle Anbieter',
      modelCount: '{count} Modelle',
      groupCount: '{count} Gruppen',
      exportCsv: 'CSV exportieren',
      exportCsvLabel: 'Aktuelle Modelle als CSV exportieren',
      rate: 'Faktor',
      viewMode: 'Modellansicht',
      cardView: 'Kartenansicht',
      tableView: 'Tabellenansicht',
      clearFilters: 'Filter löschen',
      copyName: 'Modellnamen kopieren',
      copyNameLabel: 'Modellnamen für {model} kopieren',
      priceDetails: 'Preisdetails anzeigen',
      priceDetailsLabel: 'Preisdetails für {model} anzeigen',
      mediaPriceLabel: 'Stückpreis im Standardzeitraum',
      tokenPriceLabel: 'Eingabe- und Ausgabepreise pro Million Tokens im Standardzeitraum',
      tieredPricing: 'Staffelpreise',
      timePricing: 'Zeitabhängige Preise',
      subscription: 'Abonnement',
      exclusive: 'Exklusiv',
      priceNote: 'Die Karten zeigen Basispreise im Standardzeitraum. Wählen Sie ein Modell für Cache-, Staffel- und Zeitpreise.',
      filterModels: 'Modelle filtern',
      closeFilters: 'Filter schließen',
      provider: 'Anbieter',
      group: 'Gruppe',
      allGroups: 'Alle Gruppen',
      baseContextPrice: 'Diese Gruppe nutzt den Basiskontextpreis.',
      allRates: 'Alle Faktoren',
      resetFilters: 'Filter zurücksetzen',
      showModels: '{count} Modelle anzeigen',
      modelDetails: 'Modelldetails',
      closeDetails: 'Modelldetails schließen',
      imageBilling: 'Pro Bild',
      videoBilling: 'Videoabrechnung',
      requestBilling: 'Pro Anfrage',
      tokenBilling: 'Nutzungsbasiert',
      inputLabel: 'Eingabe ',
      outputLabel: 'Ausgabe ',
      csv: {
        provider: 'Anbieter',
        model: 'Modell',
        group: 'Gruppe',
        billingMode: 'Abrechnungsmodus',
        effectiveRate: 'Effektiver Faktor',
        inputPrice: 'Kanal-Eingabepreis USD/Token',
        outputPrice: 'Kanal-Ausgabepreis USD/Token',
        cacheWritePrice: 'Kanal-Cache-Schreibpreis USD/Token',
        cacheReadPrice: 'Kanal-Cache-Lesepreis USD/Token',
        requestPrice: 'Kanalpreis pro Anfrage USD',
        pricing: 'Vollständiges Kanalpreis-JSON',
        longContextBasis: 'Langkontext-Preisbasis',
        timePricing: 'Zeitpreis-JSON',
        peakPricing: 'Spitzenzeit-Preis-JSON',
        officialPricing: 'Offizielles Referenzpreis-JSON'
      }
    },
    subscriptionPlans: {
      documentTitle: 'Abo-Tarife',
      eyebrow: 'Abonnements',
      heading: 'Abo-Tarife & Enthaltene Modelle',
      subtitle: 'Wählen Sie einen planbaren KI-API-Abo-Tarif und sehen Sie jedes enthaltene Modell samt effektivem Verbrauchsabzug auf einen Blick.',
      plansCountBadge: '{count} Tarife',
      modelsCountBadge: '{count} Modelle',
      browsePaygCta: 'Pay-as-you-go-Modelle',
      manageSubscriptionsCta: 'Meine Abos',
      getStartedCta: 'Kostenlos starten',
      loadErrorTitle: 'Abo-Tarife konnten nicht geladen werden',
      loadErrorDescription: 'Bitte prüfen Sie Ihre Verbindung und versuchen Sie es erneut.',
      retry: 'Erneut versuchen',
      emptyTitle: 'Noch keine Abo-Tarife verfügbar',
      emptyDescription: 'Abo-Tarife werden derzeit eingerichtet. Sie können bereits alle Pay-as-you-go-Modelle und Token-Preise im Modellmarkt vergleichen.',
      disabledTitle: 'Abonnements sind derzeit deaktiviert',
      disabledDescription: 'Pay-as-you-go-API-Zugriff steht sofort mit Guthabenaufladung bereit.',
      offBadge: '{percent}% RABATT',
      approxCny: '≈ ¥{amount}',
      validityDay: '{count} Tag',
      validityDays: '{count} Tage',
      validityWeek: 'Woche',
      validityMonth: 'Monat',
      validityYear: 'Jahr',
      quotaHeading: 'Kontingente & Faktoren',
      rollingWindowLabel: 'Rollierendes Fenster',
      rollingWindowValue: '{limit} / {hours} Std.',
      dailyLimitLabel: 'Tageslimit',
      weeklyLimitLabel: 'Wochenlimit',
      monthlyLimitLabel: 'Monatslimit',
      unlimitedQuota: 'Unbegrenzt',
      deductionRateLabel: 'Gruppenfaktor',
      peakRateBadge: 'Spitzenzeit ×{rate} ({start}–{end})',
      extraUsageBadge: 'Guthaben-Überlauf aktiv',
      autoRenewBadge: 'Auto-Verlängerung',
      multiModelBadge: 'Multi-Modell-Pool',
      includedModelsHeading: 'Enthaltene Modelle ({count})',
      viewModelPricing: 'Preise ansehen',
      moreModels: '+{count} weitere',
      modelsByGroupFallback: 'Enthält alle aktiven Modelle, die dieser Abo-Gruppe zugeordnet sind.',
      subscribeNowCta: 'Jetzt abonnieren',
      signUpToSubscribeCta: 'Registrieren & abonnieren',
      contactToSubscribeCta: 'Support kontaktieren',
      matrixHeading: 'Enthaltene Modelle & Abo-Verbrauchsraten',
      matrixSubtitle: 'Jeder API-Aufruf wird zu den untenstehenden effektiven Raten von Ihrem Abo-Kontingent abgezogen — im direkten Vergleich zu den offiziellen Preisen.',
      allPlansTab: 'Alle Tarife',
      searchPlaceholder: 'Modelle, Anbieter oder Tarife suchen...',
      searchLabel: 'Enthaltene Modelle durchsuchen',
      allProviders: 'Alle Anbieter',
      clearFilters: 'Filter zurücksetzen',
      colModel: 'Modell',
      colProvider: 'Anbieter',
      colPlans: 'Tarif',
      colSubscriptionRate: 'Abo-Verbrauchsrate',
      colOfficialPrice: 'Offizielle Referenz',
      colSavings: 'Ersparnis',
      inputShort: 'Eing.',
      outputShort: 'Ausg.',
      cacheShort: 'Cache',
      perMillionUnit: '/ 1M',
      saveBadge: '-{percent}%',
      noMatchingModelsTitle: 'Keine passenden Modelle gefunden',
      noMatchingModelsDesc: 'Löschen Sie die Suche oder wählen Sie einen anderen Tarif oder Anbieter.',
      matrixFootNote: 'Das Abo-Kontingent wird in USD anhand des Gruppenfaktors und der modellbezogenen Preisregeln berechnet. Offizielle Preise dienen dem Vergleich.'
    }
  },
  publicHome: {
    documentTitle: 'Startseite',
    siteSubtitle: 'KI-API-Gateway-Plattform',
    announcement: {
      newModel: 'Neues Modell',
      label: 'Neues Modell {model} entdecken',
      unifiedApi: 'Eine API',
      simplifyDevelopment: 'KI-Anwendungen mühelos entwickeln'
    },
    hero: {
      title: 'Nur eine API',
      subtitle: 'Verbinden Sie sich mit führenden KI-Modellen',
      description: 'Greifen Sie über eine einzige API auf führende KI-Modelle zu. Weniger Integrationsaufwand, mehr Zeit für Ihr Produkt.'
    },
    actions: {
      dashboard: 'Konsole öffnen',
      getStarted: 'Loslegen',
      documentation: 'Dokumentation'
    },
    getStarted: {
      title: 'Starten Sie mit {siteName}',
      description: 'Erstellen Sie einen API-Schlüssel, um Ihre gewählten Modelle aufzurufen.'
    },
    services: {
      eyebrow: 'Für Entwickler gebaut',
      title: 'Alles, was Sie zum Entwickeln brauchen',
      description: 'Vom Modellzugriff bis zur Nutzungsverwaltung für jede Ihrer Ideen',
      unifiedApi: {
        title: 'Einheitlicher API-Zugriff',
        description: 'Verbinden Sie Modellanbieter über ein Gateway mit vertrauten API-Formaten.'
      },
      modelSelection: {
        title: 'Flexible Modellauswahl',
        description: 'Wählen Sie verfügbare Modelle für Chat, Code und kreative Aufgaben.'
      },
      usage: {
        title: 'Nutzung auf einen Blick',
        description: 'Verfolgen Sie Anfragen, Token-Verbrauch und genaue Kosten in der Konsole.'
      },
      costs: {
        title: 'Klare, planbare Kosten',
        description: 'Planen Sie Anfragen anhand von Modellpreisen, tatsächlicher Nutzung und Kontingenten.'
      },
      keys: {
        title: 'Dedizierte API-Schlüssel',
        description: 'Erstellen und verwalten Sie Schlüssel mit Berechtigungen und Limits pro Anwendung.'
      },
      multimodal: {
        title: 'Multimodale Anwendungen',
        description: 'Nutzen Sie Text-, Bild- und weitere unterstützte Modellfunktionen in Ihren Produkten.'
      }
    },
    quickstart: {
      eyebrow: 'Schnellstart',
      title: 'In wenigen Codezeilen verbunden',
      description: 'Behalten Sie Ihren Workflow und integrieren Sie KI in drei Schritten',
      dashboard: {
        title: 'Konsole öffnen',
        description: 'Prüfen Sie Ihr Konto und verwalten Sie Ihre KI-Dienste.'
      },
      register: {
        title: 'Konto erstellen',
        description: 'Registrieren Sie sich, um Modelle und Anfragen in der Konsole zu verwalten.'
      },
      login: {
        title: 'Anmelden',
        description: 'Melden Sie sich an, um Modelle und Anfragen in der Konsole zu verwalten.'
      },
      createKey: {
        title: 'API-Schlüssel erstellen',
        description: 'Erstellen Sie einen eigenen Schlüssel mit passenden Rechten und Limits.'
      },
      connectApp: {
        title: 'Anwendung verbinden',
        description: 'Endpunkt und Schlüssel eintragen und ein verfügbares Modell auswählen.'
      },
      apiEndpoint: 'API-Endpunkt',
      copyEndpoint: 'API-Endpunkt kopieren'
    },
    examples: {
      protocolsLabel: 'API-Protokollbeispiele',
      protocols: {
        chat: 'Chat',
        responses: 'Responses',
        claude: 'Claude',
        gemini: 'Gemini'
      },
      request: 'ANFRAGE',
      response: 'ANTWORT',
      copy: 'Kopieren',
      copied: 'Kopiert',
      copyRequest: 'Anfragebeispiel kopieren',
      requestCopied: 'Anfragebeispiel kopiert',
      requestLabel: 'Beispiel-Anfrageformat',
      responseLabel: 'Beispiel-Antwortformat',
      example: 'Beispiel',
      note: 'Nur ein Formatbeispiel. Ersetzen Sie Schlüssel und Modell-ID durch Ihre eigenen Werte.',
      prompt: 'Hallo!',
      reply: 'Hallo! Wie kann ich Ihnen heute helfen?'
    },
    applications: {
      eyebrow: 'Für Ihre Ideen gemacht',
      title: 'Eine Plattform, zahllose Möglichkeiten',
      description: 'Vom Arbeitsalltag bis zu Ihrem nächsten Produkt',
      chat: {
        title: 'KI-Unterhaltungen',
        description: 'Bauen Sie Assistenten, Kundensupport und Wissenstools für natürliche Dialoge.'
      },
      coding: {
        title: 'Softwareentwicklung',
        description: 'Code erzeugen, verstehen und debuggen für schnellere Entwicklung.'
      },
      writing: {
        title: 'Texterstellung',
        description: 'Von der Idee zum Entwurf mit Unterstützung beim Schreiben, Übersetzen und Strukturieren.'
      },
      images: {
        title: 'Bilderzeugung',
        description: 'Verwandeln Sie Ideen in visuelle Inhalte mit verfügbaren Bildmodellen.'
      },
      analysis: {
        title: 'Datenanalyse',
        description: 'Komplexe Informationen zusammenfassen, Details extrahieren und auswerten.'
      }
    },
    capabilities: {
      label: 'Plattformfunktionen',
      unifiedApi: {
        title: 'Eine Verbindung',
        description: 'Kompatibel mit führenden API-Protokollen'
      },
      models: {
        title: 'Ihre Wahl',
        description: 'Wählen Sie passende Modelle für Ihren Bedarf'
      },
      usage: {
        title: 'Klare Nutzung',
        description: 'Anfragen und Kosten im Blick'
      },
      control: {
        title: 'Volle Kontrolle',
        description: 'Schlüssel und Kontingente zentral verwalten'
      }
    }
  },
  modelPlaza: {
    title: 'Modell-Plaza',
    description: 'Verfügbare Modelle und Preise nach Gruppe durchsuchen',
    loading: 'Wird geladen...',
    empty: 'Keine Gruppen vorhanden',
    loadFailed: 'Modell-Plaza konnte nicht geladen werden',
    noSearchResult: 'Keine passenden Modelle',
    anonymousHint: 'Es werden öffentlich sichtbare Modelle angezeigt. Weitere Flaggschiff-Modelle, exklusive Gruppen und persönliche Preise sind nach der Anmeldung verfügbar.',
    filters: {
      platformLabel: 'Plattform',
      groupLabel: 'Gruppe',
      allGroups: 'Alle Gruppen',
      rateLabel: 'Faktor',
      allRates: 'Alle Faktoren',
      modelLabel: 'Modell',
      searchPlaceholder: 'Modelle suchen',
      all: 'Alle',
      resetFilters: 'Filter zurücksetzen',
      clearFilters: 'Filter löschen',
      autoRelaxedHint: 'Konfliktfilter wurde automatisch auf Alle zurückgesetzt'
    },
    badges: {
      exclusive: 'Exklusiv',
      subscription: 'Abonnement'
    },
    detail: {
      noModels: 'Für diese Gruppe sind keine Modelle konfiguriert',
      noPricing: 'Preise nicht konfiguriert',
      peakNote: 'Spitzenzeit {window}: Abrechnungsfaktor ×{multiplier}',
      independentRateItemImage: 'Bild ×{multiplier}',
      independentRateItemVideo: 'Video ×{multiplier}',
      independentRateItemTool: 'Tools ×{multiplier}',
      independentRateNote: 'Unabhängiger Abrechnungsfaktor: {items} (fester Faktor; übernimmt keinen Gruppen- oder persönlichen Faktor)',
      longContextDisabledNote: 'Langkontext-Staffelpreise sind für diese Gruppe deaktiviert: Anfragen über dem Schwellenwert werden zum Basistarif abgerechnet'
    },
    table: {
      model: 'Modell',
      input: 'Eingabe',
      output: 'Ausgabe',
      cache: 'Cache',
      cacheWrite: 'Schreiben',
      cacheRead: 'Lesen',
      cacheWriteShort: 'S',
      cacheReadShort: 'L',
      tierHint: 'Die gesamte Anfrage wird nach der Stufe des Gesamtkontexts (Eingabe + Cache-Schreiben + Cache-Lesen) abgerechnet',
      tierHintMarginal: 'Nur der Anteil oberhalb der Schwelle wird in dieser Stufe abgerechnet; Ausgaben bleiben unverändert',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: 'Bei weitergeleitetem Reasoning-Aufwand {effort} werden Kosten und Kontingent mit {multiplier} multipliziert. Nicht konfigurierte Stufen nutzen 1×',
      marginalBadge: 'nur Mehrverbrauch-Stufen',
      timePricingHint: 'Anfragen in diesem Zeitraum ({timezone}) werden mit {rate}x abgerechnet (Faktor {base} × Zeitraumfaktor {multiplier})',
      timePricingHintWeekdays: 'Nur werktags (Mo–Fr) werden Anfragen in diesem Zeitraum ({timezone}) mit {rate}x abgerechnet (Faktor {base} × Zeitraumfaktor {multiplier}); am Wochenende gelten Standardpreise',
      timePricingHintPeak: '; dieser Faktor schließt Spitzenzeiten aus — bei Überschneidung mit {window} wird zusätzlich mit ×{multiplier} multipliziert',
      timePricingRowHint: 'Anfragen in diesem Zeitraum ({timezone}) werden nach dieser Zeile abgerechnet',
      timePricingRowHintWeekdays: 'Nur werktags (Mo–Fr) gelten in diesem Zeitraum ({timezone}) diese Preise; am Wochenende gelten Standardpreise',
      timePricingRowHintPeak: '; diese Preise schließen Spitzenzeiten aus — bei Überschneidung mit {window} wird zusätzlich mit ×{multiplier} multipliziert',
      timePricingPeak: 'Spitzenzeit',
      timePricingWeekdays: 'Werktags',
      timePricingRateHint: 'Effektiver Faktor {rate} × Zeitraumfaktor {multiplier}',
      paidPrice: 'Ihr Preis (rabattiert)',
      officialPrice: 'Offizieller Preis',
      rate: 'Faktor',
      unitPerMillion: '$ / 1 Mio. Tokens',
      unitPerMillionCny: '¥ / 1 Mio. Tokens',
      unitPerMillionNeutral: '/ 1 Mio. Tokens',
      perUnitRequest: '/ Anfrage',
      perUnitImage: '/ Bild',
      perUnitVideo: '/ s',
      perUnitPage: '/ Seite',
      perUnitMillionChars: '/ 1 Mio. Zeichen',
      perUnitHour: '/ Std.',
      perRequest: 'Pro Anfrage',
      perImage: 'Pro Bild',
      perVideo: 'Pro Sekunde',
      perTool: 'Tool',
      billingLabel: 'Abrechnungs-ID',
      toolSearch: 'Web- & Bildsuche',
      toolFetch: 'Web-Abruf',
      toolOcr: 'Dokument-OCR',
      toolTts: 'Sprachsynthese TTS',
      toolAsr: 'Spracherkennung ASR',
      customReference: 'Benutzerdefiniert',
      customReferenceHint: 'Diese Gruppe hat einen benutzerdefinierten Preis für dieses Modell; die Referenzspalte zeigt Ihren benutzerdefinierten Basispreis, während Langkontext-Stufen weiterhin der offiziellen Vorgabe folgen.',
      copyModelId: 'Modell-ID {model} kopieren'
    },
    nav: {
      login: 'Anmelden',
      backToDashboard: 'Zur Konsole'
    }
  },
  pagination: {
    previous: 'Zurück',
    next: 'Weiter'
  },
  common: {
    loading: 'Wird geladen...',
    submitting: 'Wird gesendet...',
    justNow: 'gerade eben',
    peakRateTooltip: 'Spitzenzeittarif: {window}',
    peakRateImageNote: '; nach Tokens abgerechnete Bild-Tokens sind ebenfalls betroffen, Bild-Stückpreise bleiben unverändert',
    save: 'Speichern',
    saved: 'Erfolgreich gespeichert',
    deleted: 'Erfolgreich gelöscht',
    cancel: 'Abbrechen',
    delete: 'Löschen',
    edit: 'Bearbeiten',
    create: 'Erstellen',
    apply: 'Anwenden',
    clear: 'Leeren',
    creating: 'Wird erstellt...',
    required: 'Erforderlich',
    sending: 'Wird gesendet...',
    tryAgain: 'Bitte erneut versuchen',
    update: 'Aktualisieren',
    confirm: 'Bestätigen',
    reset: 'Zurücksetzen',
    search: 'Suchen',
    filter: 'Filtern',
    export: 'Exportieren',
    import: 'Importieren',
    actions: 'Aktionen',
    status: 'Status',
    name: 'Name',
    email: 'E-Mail',
    password: 'Passwort',
    submit: 'Absenden',
    back: 'Zurück',
    next: 'Weiter',
    yes: 'Ja',
    no: 'Nein',
    all: 'Alle',
    none: 'Keine',
    selectAll: 'Alle auswählen',
    noData: 'Keine Daten',
    expand: 'Aufklappen',
    collapse: 'Zuklappen',
    success: 'Erfolg',
    error: 'Fehler',
    critical: 'Kritisch',
    warning: 'Warnung',
    info: 'Hinweis',
    active: 'Aktiv',
    inactive: 'Inaktiv',
    more: 'Mehr',
    close: 'Schließen',
    toggleMenu: 'Menü umschalten',
    userMenu: 'Benutzermenü',
    pageNotFound: 'Seite nicht gefunden',
    enabled: 'Aktiviert',
    disabled: 'Deaktiviert',
    total: 'Gesamt',
    balance: 'Guthaben',
    availableBalance: 'Verfügbares Guthaben',
    frozenBalance: 'Eingefrorenes Guthaben',
    totalBalance: 'Gesamtguthaben',
    available: 'Verfügbar',
    copiedToClipboard: 'In die Zwischenablage kopiert',
    copied: 'Kopiert',
    copyFailed: 'Kopieren fehlgeschlagen',
    verifying: 'Wird geprüft...',
    processing: 'Wird verarbeitet...',
    contactSupport: 'Support kontaktieren',
    add: 'Hinzufügen',
    invalidEmail: 'Bitte geben Sie eine gültige E-Mail-Adresse ein',
    optional: 'optional',
    selectOption: 'Option auswählen',
    "selectKeyboardHint": "↑↓ wählen · Enter bestätigen · Esc schließen",
    "sortAscending": "Aufsteigend",
    "sortDescending": "Absteigend",
    "todayUsed": "Heute verbraucht",
    "quickRecharge": {
      "heading": "Schnellaktionen",
      "online": "Aufladen",
      "redeemCode": "Code einlösen",
      "billing": "Bestellungen",
    },
    searchPlaceholder: 'Suchen...',
    noOptionsFound: 'Keine Optionen gefunden',
    noGroupsAvailable: 'Keine Gruppen verfügbar',
    unknownError: 'Ein unbekannter Fehler ist aufgetreten',
    saving: 'Wird gespeichert...',
    selectedCount: '({count} ausgewählt)',
    refresh: 'Aktualisieren',
    autoRefresh: {
      title: 'Auto-Aktualisierung',
      enable: 'Auto-Aktualisierung aktivieren',
      countdown: 'Auto-Aktualisierung: {seconds}s',
      seconds: '{n} Sekunden'
    },
    view: 'Anzeigen',
    settings: 'Einstellungen',
    chooseFile: 'Datei wählen',
    upload: 'Hochladen',
    remove: 'Entfernen',
    noFileSelected: 'Keine Datei ausgewählt',
    selectedFile: 'Ausgewählt: {name}',
    fileReadFailed: 'Datei konnte nicht gelesen werden',
    selectImageFile: 'Bitte eine Bilddatei auswählen',
    fileTooLargeKb: 'Datei zu groß ({size} KB), max. {max} KB',
    copy: 'Kopieren',
    notAvailable: 'k. A.',
    now: 'Jetzt',
    today: 'Heute',
    tomorrow: 'Morgen',
    unknown: 'Unbekannt',
    minutes: 'Min.',
    time: {
      never: 'Nie',
      justNow: 'Gerade eben',
      minutesAgo: 'vor {n} Min.',
      hoursAgo: 'vor {n} Std.',
      daysAgo: 'vor {n} T.',
      countdown: {
        daysHours: '{d}T {h}Std',
        hoursMinutes: '{h}Std {m}Min',
        minutes: '{m}Min',
        withSuffix: 'noch {time}'
      }
    }
  },
  docs: {
    title: 'Dokumentation',
    adminTitle: 'Dokumentationsverwaltung',
    console: 'Konsole',
    categories: 'Kategorien',
    onThisPage: 'Auf dieser Seite',
    search: 'Docs durchsuchen',
    searchPlaceholder: 'Gesamte Dokumentation durchsuchen',
    searchHint: 'Suchen Sie nach Titeln, Texten und Codebeispielen.',
    noResults: 'Keine passenden Dokumente',
    notFound: 'Dieses Dokument ist nicht verfügbar',
    empty: 'Noch keine Dokumente veröffentlicht',
    unavailable: 'Dieser Seitenmodus schränkt den Zugriff auf die Dokumentation ein',
    loadFailed: 'Dokumentation konnte nicht geladen werden',
    retry: 'Erneut versuchen',
    back: 'Zurück zur Dokumentation',
    public: 'Öffentlich',
    authenticated: 'Angemeldete Nutzer',
    previous: 'Zurück',
    next: 'Weiter',
    more: 'Weiterlesen',
    copy: 'Kopieren',
    copied: 'Kopiert',
    copyFailed: 'Kopieren fehlgeschlagen',
    note: 'Hinweis',
    tip: 'Tipp',
    important: 'Wichtig',
    warning: 'Warnung',
    caution: 'Achtung',
    articles: 'Artikel',
    categoryTranslateAll: 'Alle Kategorien automatisch übersetzen',
    categoryI18nTitle: 'Lokalisierte Kategorienamen',
    categoryI18nHint: 'Leer lassen, um den Standardnamen zu verwenden.',
    categoryAutoTranslate: 'Automatisch übersetzen',
    categoryTranslating: 'Übersetze...',
    categoryTranslateProgress: 'Kategorien werden übersetzt ({current}/{total})...',
    categoryTranslateSuccess: 'Kategorieübersetzungen ausgefüllt. Zum Übernehmen speichern.',
    categoryTranslateFailed: 'Kategorien konnten nicht übersetzt werden. Prüfen Sie die Übersetzungseinstellungen.',
    categoryTranslateAllSuccess: 'Kategorien übersetzt: {translated} aktualisiert, {skipped} übersprungen.',
    categoryTranslateAllWithErrors: 'Kategorien mit Fehlern übersetzt: {translated} aktualisiert, {skipped} übersprungen, {failed} fehlgeschlagen.',
    translation: {
      title: 'Artikelübersetzungen',
      hint: 'Übersetzt Titel, Zusammenfassung, SEO-Felder und Markdown im Hintergrund mit dem konfigurierten Anbieter (Bilibili oder OpenAI). Übersetzungen gehen mit dem Artikel live.',
      settings: 'Übersetzungseinstellungen',
      source: 'Ausgangssprache',
      queue: 'Übersetzungen einreihen',
      queueing: 'Wird eingereiht...',
      selectAll: 'Alle auswählen',
      selectNone: 'Auswahl aufheben',
      missing: 'Nicht übersetzt',
      queued: 'In Warteschlange',
      running: 'Wird übersetzt',
      ready: 'Bereit',
      live: 'Veröffentlicht',
      stale: 'Quelle aktualisiert',
      failed: 'Fehlgeschlagen',
      retrying: 'Wiederholung ausstehend',
      open: 'Übersetzung öffnen',
      statusFailed: 'Übersetzungsstatus konnte nicht geladen werden.',
      queuedToast: 'Übersetzungsaufträge eingereiht. Sie laufen im Hintergrund.',
      availableLanguages: 'Auch verfügbar in'
    }
  },
  home: {
    viewOnGithub: 'Auf GitHub ansehen',
    viewDocs: 'Dokumentation anzeigen',
    docs: 'Docs',
    switchToLight: 'Helles Design',
    switchToDark: 'Dunkles Design',
    dashboard: 'Dashboard',
    login: 'Anmelden',
    getStarted: 'Loslegen',
    goToDashboard: 'Zum Dashboard'
  },
  operations: {
    sourceQuestion: 'Wie haben Sie von uns erfahren?',
    optional: 'Optional',
    noSourceSelected: 'Keine Angabe',
    sourceNote: 'Sagen Sie uns, wo Sie uns gefunden haben',
    sourceLabels: {
      google: 'Google-Suche',
      bing: 'Bing-Suche',
      friend: 'Empfehlung',
      blog_forum: 'Blog oder Fachforum',
      other: 'Sonstiges',
      unknown: 'Nicht angegeben'
    },
    notifications: 'Benachrichtigungszentrum',
    notificationHistory: 'Alle Benachrichtigungen',
    notificationPreferences: 'Gruppenbenachrichtigungen',
    notificationPreferencesHint: 'Wählen Sie die Gruppen aus, für die Sie Hinweise zu neuen Angeboten, Abschaltungen und Preisänderungen erhalten möchten.',
    subscribed: 'Abonniert',
    unsubscribed: 'Abgemeldet',
    noAvailableGroups: 'Keine Gruppen verfügbar.',
    subscriptionGroup: 'Abo-Gruppe',
    standardBalanceGroup: 'Standard-Guthabengruppe',
    notificationGroup: 'Gruppe',
    groupPreferencesPartial: 'Einige Gruppen konnten nicht geladen werden.',
    clearGroupFilter: 'Gruppenfilter entfernen',
    kind: {
      price_increase: 'Preiserhöhung',
      price_decrease: 'Preissenkung',
      new_plan: 'Neuer Tarif',
      plan_unlisted: 'Tarif entfernt',
      new_group: 'Neue Gruppe',
      group_unlisted: 'Gruppe entfernt',
      system: 'Systemankündigung',
      activity: 'Aktion'
    },
    unreadOnly: 'Nur ungelesene',
    audienceModes: {
      all: 'Alle Nutzer',
      groups: 'Ausgewählte Gruppen',
      users: 'Ausgewählte Nutzer'
    },
    selectGroups: 'Eine oder mehrere Gruppen auswählen',
    invalidAudience: 'Wählen Sie mindestens eine Gruppe oder geben Sie gültige Nutzer-IDs ein.',
    linkedTarget: 'Verknüpfte Gruppe oder Tarif',
    linkedPlan: 'Abo-Tarife',
    noLinkedTarget: 'Keine verknüpfte Gruppe oder Tarif',
    selectStandardGroup: 'Standard-Guthabengruppe auswählen',
    openPlan: 'Abo-Tarif ansehen',
    openGroup: 'Gruppe ansehen',
    groupUnavailable: 'Diese Gruppe ist derzeit nicht verfügbar.',
    standardRateMultiplier: 'Basis-Gruppenfaktor',
    noNotifications: 'Keine Benachrichtigungen',
    planUnavailable: 'Dieser Abo-Tarif ist derzeit nicht verfügbar.',
    unreadCount: 'Ungelesen'
  },
  channelStatus: {
    websiteStatus: 'Webseitenstatus',
    uptime: {
      up: 'Betriebsbereit',
      down: 'Störung',
      maintenance: 'Wartung',
      unknown: 'Unbekannt'
    },
    opensInNewTab: '(öffnet in neuem Tab)'
  },
  nav: {
    dashboard: 'Dashboard',
    emailBroadcasts: 'E-Mail-Broadcasts',
    apiKeys: 'API-Schlüssel',
    playground: 'Playground',
    playgroundDescription: 'KI-Modelle live mit Streaming-Telemetrie und Kostenersparnis testen',
    teams: 'Teams',
    teamsDescription: 'Gemeinsames USD-Guthaben mit Ausgabenlimits pro Mitglied und Nutzungsübersicht',
    usage: 'Nutzung',
    profile: 'Profil',
    modelPlaza: 'Modell-Plaza',
    lightMode: 'Heller Modus',
    language: 'Sprache',
    darkMode: 'Dunkler Modus',
    collapse: 'Einklappen',
    expand: 'Ausklappen',
    logout: 'Abmelden',
    docs: 'Docs',
    channelStatus: 'Kanalstatus',
    recharge: 'Aufladen',
    mySubscriptions: 'Meine Abos',
    sections: {
      overview: 'Übersicht',
      resources: 'Ressourcen',
      operations: 'Betrieb',
      system: 'System',
      workspace: 'Arbeitsbereich',
      services: 'Dienste',
      billing: 'Abrechnung & Boni',
      account: 'Konto'
    }
  },
  errors: {
    pageNotFound: 'Seite nicht gefunden',
    pageNotFoundDescription: 'Die gesuchte Seite existiert nicht oder wurde verschoben.',
    goBack: 'Zurück',
    goToDashboard: 'Zum Dashboard',
    goToHome: 'Zur Startseite',
    needHelp: 'Brauchen Sie Hilfe?',
    contactSupport: 'Support kontaktieren'
  },
  seo: {
    home: {
      title: 'Einheitliches KI-API-Gateway für Claude, GPT & Gemini',
      description: 'Nutzen Sie Claude, GPT und Gemini über eine OpenAI- und Anthropic-kompatible API. Läuft mit Claude Code, Cursor & Codex CLI zu vergünstigten Preisen und Zero Data Retention.'
    },
    market: {
      title: 'KI-Modellpreise & API-Preisvergleich',
      description: 'Vergleichen Sie Eingabe-, Ausgabe- und Cache-Token-Preise öffentlicher KI-Modelle. Melden Sie sich an, um die für Ihr Konto verfügbaren Modelle und Tarife zu sehen.'
    },
    plans: {
      title: 'KI-API-Abo-Tarife & Enthaltene Modelle',
      description: 'Vergleichen Sie KI-API-Abo-Pläne, enthaltene Modelle, rollierende Kontingente und rabattierte Verbrauchsraten je Modell.'
    },
    docs: {
      title: 'API-Dokumentation',
      description: 'Verbinden Sie sich mit dem einheitlichen KI-API-Gateway, konfigurieren Sie OpenAI-, Anthropic- und Gemini-SDKs sowie Coding-Agenten und API-Schlüssel.'
    },
    quickstart: {
      title: 'Schnellstart-Anleitung — Claude Code, Cursor & Codex CLI',
      description: 'Vom API-Schlüssel bis zur ersten Streaming-Anfrage in wenigen Minuten. Direkte Einrichtung für Claude Code, Cursor, Codex CLI und SDKs.'
    },
    status: {
      title: 'Dienststatus',
      description: 'Prüfen Sie die Live-Verfügbarkeit des KI-API-Gateways, den Ingress-Bereitschaftsstatus und die Latenz der Inferenz-Endpunkte.'
    },
    support: {
      title: 'Support & Hilfe-Center',
      description: 'Erhalten Sie technische Hilfe und Abrechnungs-Support mit Request-ID-Diagnose, Dokumentation und direkten Support-Kanälen.'
    },
    partners: {
      title: "Partner- & Reseller-Programm — Einheitliches KI-API-Gateway",
      description: "Werden Sie KI-API-Reseller, Kanalpartner oder Community-Partner mit einheitlichem Multi-Modell-Routing, Live-Monitoring, Zero Data Retention und direktem Onboarding."
    },
    terms: {
      title: 'Kundenbedingungen & Vereinbarungen',
      description: 'Lesen Sie die Nutzungsbedingungen, Richtlinien zur zulässigen Nutzung und rechtlichen Vereinbarungen für das KI-API-Gateway.'
    },
    privacy: {
      title: 'Datenschutz- & Zero-Data-Retention-Richtlinie',
      description: 'Erfahren Sie, wie wir Entwicklerdaten mit strikter Zero Data Retention für API-Prompts und Antworten, minimalen Abrechnungslogs und DSGVO-Kontrollen schützen.'
    },
    refundPolicy: {
      title: 'Rückerstattungsrichtlinie',
      description: 'Transparente Regeln für die Rückerstattung ungenutzter Prepaid-API-Guthaben, Self-Service-Anträge, Bedingungen und Bearbeitungszeiten.'
    },
    tokushoho: {
      title: 'Angaben nach japanischem Handelsrecht (Tokushoho)',
      description: 'Gesetzliche Pflichtangaben für Kunden in Japan (Tokushoho) zu Betreiber, Preisen, Zahlungsmethoden, Bereitstellung und Rückerstattungen.'
    }
  },
  themeConfig: {
    title: 'Design-Einstellungen',
    description: 'Passen Sie Darstellung, Farbschema, Eckenradius, Schriftart und Layout an.',
    openSettings: 'Design-Einstellungen',
    theme: 'Design',
    appearance: 'Darstellung',
    modes: {
      system: 'System',
      light: 'Hell',
      dark: 'Dunkel'
    },
    colorPreset: 'Farbschema',
    presets: {
      default: 'Standard',
      anthropic: 'Anthropic',
      roseGarden: 'Rosengarten',
      lakeView: 'Seeblick',
      sunsetGlow: 'Abendrot',
      forestWhisper: 'Wald',
      oceanBreeze: 'Meeresbrise',
      lavenderDream: 'Lavendel',
      neutral: 'Neutral'
    },
    radius: 'Eckenradius',
    radiusOptions: {
      none: '0',
      sm: 'SM',
      md: 'MD',
      lg: 'LG'
    },
    font: 'Schriftart',
    fontOptions: {
      system: 'System',
      sans: 'Sans',
      serif: 'Serif'
    },
    sidebarStyle: 'Seitenleisten-Stil',
    sidebarVariants: {
      inset: 'Eingebettet',
      floating: 'Schwebend',
      sidebar: 'Klassisch'
    },
    reset: 'Standard wiederherstellen'
  },
  "auth": {
    "defaultSubtitle": "Einheitliches KI-API-Gateway",
  },
  "commandPalette": {
    "placeholder": "Seiten, Aktionen oder Pfade suchen…",
    "currentPage": "Aktuelle Seite",
    "groups": {
      "recent": "Zuletzt besucht",
      "navigation": "Navigation",
      "admin": "Verwaltung",
      "quickActions": "Schnellaktionen",
    },
    "actions": {
      "toggleTheme": "Hell-/Dunkelmodus umschalten",
      "toggleThemeDesc": "Zwischen hellem und dunklem Erscheinungsbild wechseln",
      "focusSearch": "Seitensuche fokussieren",
      "focusSearchDesc": "Zum Suchfeld dieser Seite springen",
    },
    "emptyHint": "Versuchen Sie einen Seitennamen, Pfad oder Begriff (z. B. Schlüssel, Bestellungen, Design)",
    "clearSearch": "Suche leeren",
    "shortcuts": {
      "palette": "Palette",
      "theme": "Design",
      "pageSearch": "Seitensuche",
      "navigate": "Navigieren",
      "select": "Auswählen",
      "close": "Schließen",
    },
  },
  commandMenu: {
    title: 'Befehlsmenü',
    placeholder: 'Seiten oder Befehle suchen...',
    empty: 'Keine passenden Ergebnisse gefunden.',
    groups: {
      navigation: 'Navigation',
      theme: 'Design'
    },
    actions: {
      switchToLight: 'Zum hellen Design wechseln',
      switchToDark: 'Zum dunklen Design wechseln',
      switchToSystem: 'Systemdesign verwenden',
      openThemeSettings: 'Design-Einstellungen öffnen'
    },
    hints: {
      navigate: 'Navigieren',
      select: 'Auswählen',
      close: 'Schließen'
    }
  },
  publicPortal: {
    nav: {
      quickstart: 'Schnellstart',
      download: 'Herunterladen',
      serviceStatus: 'Dienststatus',
      partners: "Partner",
      support: 'Support',
      terms: 'Kundenbedingungen',
      privacy: 'Datenschutzrichtlinie',
      refundPolicy: 'Rückerstattungsrichtlinie',
      tokushoho: 'Gesetzliche Angaben (Japan)'
    },
    quickstart: {
      documentTitle: 'Schnellstart-Anleitung',
      eyebrow: 'Einstiegsleitfaden',
      title: 'Von den Modellpreisen zu Ihrer ersten Streaming-Anfrage',
      subtitle: 'Folgen Sie diesen sechs Schritten: Modelle und Preise prüfen, Konto aufladen, API-Schlüssel erstellen, Streaming-Anfrage senden und Nutzung samt Request ID kontrollieren.',
      primaryCtaAuthenticated: 'Konsole öffnen',
      primaryCtaRegister: 'Konto erstellen',
      primaryCtaLogin: 'Anmelden',
      secondaryCtaModels: 'Modellverzeichnis öffnen',
      secondaryCtaDocs: 'Dokumentation lesen',
      copyBaseUrl: 'Base-URL kopieren',
      baseUrlCopied: 'Base-URL kopiert',
      firstRequestTitle: 'Erste Streaming-Anfrage',
      placeholdersHint: 'Platzhalter: Ersetzen Sie YOUR_API_KEY durch Ihren Konsolenschlüssel und MODEL_ID durch eine verfügbare Modell-ID aus dem Verzeichnis.',
      stepsOutlineTitle: 'Integrationsschritte',
      jumpToSnippet: 'Zum Anfragebeispiel springen',
      endpointsSummary: 'Kompatible Endpunkte: {openai} · {anthropic}',
      registrationDisabledBadge: 'Registrierung geschlossen',
      paymentDisabledBadge: 'Nur Einlösecode',
      stepShort: {
        pricing: 'Modelle & Preise',
        account: 'Konto',
        payment: 'Guthaben & Code',
        apiKey: 'API-Schlüssel',
        stream: 'Erster Stream',
        usage: 'Nutzung & Request-ID',
      },
      stepLabel: 'Schritt {step}',
      steps: {
        pricing: {
          title: '1. Preise und Modellverzeichnis prüfen',
          description: 'Prüfen Sie verfügbare Gruppen, Abrechnungsarten (Token, Anfrage, Bild oder Video) und Preise vor dem Start.',
          actionModels: 'Modellverzeichnis öffnen',
          actionLoginModels: 'Anmelden für Modelle',
          actionDocs: 'Dokumentation öffnen',
          noteProtected: 'Für den Zugriff auf das Modellverzeichnis ist auf dieser Instanz eine Anmeldung erforderlich.'
        },
        account: {
          title: '2. Registrieren oder anmelden',
          description: 'Erstellen Sie ein Konto oder melden Sie sich an, um Schlüssel, Zahlungen und Nutzungsprotokolle zu verwalten. Prüfen Sie vorab die konfigurierten Bedingungen.',
          actionRegister: 'Konto erstellen',
          actionLogin: 'Anmelden',
          actionConsole: 'Zum Dashboard',
          actionTerms: 'Kundenbedingungen',
          registrationClosedNote: 'Die Selbstregistrierung ist derzeit geschlossen; melden Sie sich mit einem bestehenden Konto an.'
        },
        payment: {
          title: '3. Guthaben aufladen oder Tarif aktivieren',
          description: 'Laden Sie Guthaben auf oder buchen Sie einen Tarif über die hier eingerichteten Zahlungsarten.',
          actionPayment: 'Zur Zahlung',
          actionRedeem: 'Guthabencode einlösen',
          actionOrders: 'Meine Bestellungen',
          noteRedeemOnly: 'Online-Zahlung ist auf dieser Instanz nicht aktiviert. Nutzen Sie einen Einlösecode oder den Support.'
        },
        apiKey: {
          title: '4. API-Schlüssel erstellen',
          description: 'Erzeugen Sie in der Konsole einen API-Schlüssel und wählen Sie die Gruppe mit Ihrem gewünschten Modell.',
          actionKeys: 'API-Schlüssel erstellen',
          tip: 'Bewahren Sie Schlüssel sicher auf dem Server oder lokal auf. Nutzen Sie getrennte Schlüssel je Anwendung für eigene Limits.'
        },
        stream: {
          title: '5. Erste Streaming-Anfrage senden',
          description: 'Richten Sie Ihren OpenAI- oder Anthropic-Client mit aktiviertem stream auf die Gateway-Basis-URL aus. Mit curl -i sehen Sie den Antwort-Header X-Client-Request-ID.',
          baseUrlLabel: 'Gateway-Basis-URL',
          copySnippet: 'Beispiel kopieren',
          copied: 'Kopiert',
          openaiTab: 'OpenAI Chat (Streaming)',
          anthropicTab: 'Anthropic Messages (Streaming)',
          curlNote: 'Ersetzen Sie YOUR_API_KEY durch Ihren Schlüssel und MODEL_ID durch eine verfügbare Modell-ID.'
        },
        usage: {
          title: '6. Nutzung prüfen und Request ID kopieren',
          description: 'Prüfen Sie unter Nutzung Tokens, Latenz und Kosten Ihres Aufrufs. Kopieren Sie die gespeicherte Request ID für Support-Anfragen.',
          actionUsage: 'Nutzungsprotokoll öffnen',
          actionKeyUsage: 'Öffentliche Schlüsselabfrage',
          actionSupport: 'Hilfe benötigt? Support kontaktieren',
          requestIdNote: 'Standard-HTTP-Anfragen liefern X-Client-Request-ID im Header und speichern sie in der Nutzung als client:<X-Client-Request-ID>. WebSocket-Turns oder asynchrone Jobs können eine eigene Request ID speichern.'
        }
      },
      resourcesTitle: 'Weiterführende Links',
      resourcesSubtitle: 'Live-Status prüfen, veröffentlichte Bedingungen lesen oder den Support mit einer Request ID erreichen.'
    },
    status: {
      documentTitle: 'Dienststatus',
      eyebrow: 'Live-Bereitschaftsprüfung',
      title: 'Dienststatus',
      subtitle: 'Live-Verfügbarkeit über /ingress-ready (HA-Ingress) oder /api/v1/status (Einstiegsknoten). Nicht beobachtete Bereiche sind unten ausgewiesen.',
      refresh: 'Jetzt erneut prüfen',
      openExternalMonitor: 'Live-Statusmonitor öffnen',
      checking: 'Wird geprüft...',
      probeTarget: 'Geprüfter Endpunkt',
      httpStatus: 'HTTP-Status',
      latency: 'Prüflatenz',
      lastChecked: 'Zuletzt geprüft',
      notAvailable: 'k. A.',
      scopeBadges: {
        haIngress: 'HA-Edge-Ingress',
        nodeStatus: 'Nur Einstiegsknoten'
      },
      states: {
        checking: {
          badge: 'Prüfung läuft',
          title: 'Live-Bereitschaft wird geprüft...',
          description: 'Prüft zuerst /ingress-ready und fällt sonst auf /api/v1/status zurück.'
        },
        ready: {
          badge: 'Bereit'
        },
        readyIngress: {
          title: 'HA-Ingress ist bereit',
          description: 'Der HA-Edge-Endpunkt /ingress-ready antwortete mit HTTP 200 ("ready") für Admin, reguläre Inferenz und Responses.'
        },
        readyNode: {
          title: 'Einstiegsknoten ist bereit',
          description: 'Der antwortende Knoten meldete HTTP 200 ("ready") über /api/v1/status (nur lokale Knotenabhängigkeiten).'
        },
        notReady: {
          badge: 'Nicht verfügbar'
        },
        notReadyIngress: {
          title: 'HA-Ingress meldet nicht verfügbar',
          description: '/ingress-ready antwortete mit HTTP 503 ("unavailable"). Mindestens ein Kernbereich ist derzeit nicht verfügbar.'
        },
        notReadyNode: {
          title: 'Einstiegsknoten meldet nicht bereit',
          description: '/api/v1/status antwortete mit HTTP 503 ("not_ready"). Abhängigkeiten, Wartung oder Draining könnten aktiv sein.'
        },
        unobserved: {
          badge: 'Nicht beobachtet',
          title: 'Bereitschaftssignal ist nicht öffentlich beobachtbar',
          description: 'Weder /ingress-ready noch /api/v1/status lieferte eine erkannte Antwort (letzter HTTP-Status {status}).'
        },
        timeout: {
          badge: 'Zeitüberschreitung',
          title: 'Zeitüberschreitung bei der Bereitschaftsprüfung',
          description: 'Der Browser erhielt keine rechtzeitige Antwort von /ingress-ready oder /api/v1/status. Prüfen Sie Ihre Verbindung oder versuchen Sie es erneut.',
        },
        unreachable: {
          badge: 'Nicht erreichbar',
          title: 'Status-Endpunkte konnten nicht erreicht werden',
          description: 'Die Browser-Anfrage ist fehlgeschlagen oder abgelaufen (Netzwerkproblem, Proxy-Blockade oder Ausfall).'
        }
      },
      fallbackTrace: '/ingress-ready geprüft (HTTP {ingressStatus}), Fallback auf /api/v1/status',
      fallbackTraceError: '/ingress-ready nicht erreichbar, Fallback auf /api/v1/status',
      probeBreakdownTitle: 'Live-Prüfdetails',
      probeRows: {
        haIngressName: 'HA-Edge-Eingangsbereitschaft',
        nodeStatusName: 'Aktueller Eingangsknoten',
        notConfiguredFallback: 'Nicht konfiguriert (HTTP {status}), Knoten-Fallback',
        skippedCovered: 'Durch HA-Edge abgedeckt',
        timeout: 'Zeitüberschreitung',
        failed: 'Verbindung fehlgeschlagen',
        unexpected: 'Unerwartete Antwort (HTTP {status})',
      },
      notObservedTag: 'Nicht beobachtet',
      monitorAuthNote: 'Anmeldung erforderlich, um den Kanalmonitor zu öffnen',
      nextStepsTitle: 'Weitere Links',
      scopeTitle: 'Beobachteter vs. nicht beobachteter Umfang',
      observedTitle: 'Aktuell beobachtet',
      observedItems: {
        haIngress: 'HA-Ingress (/ingress-ready): ungecachte Prüfung für Admin-, reguläre Inferenz- und Responses-Routen.',
        nodeStatus: 'Knotenstatus (/api/v1/status): ungecachte Prüfung der Datenbank-, Redis- und Wartungszustände des antwortenden Knotens.'
      },
      unobservedTitle: 'Auf dieser Seite nicht beobachtet',
      unobservedItems: {
        history: 'Historische Verfügbarkeitswerte, SLA-Prozente und Störungschroniken werden hier nicht erfasst.',
        upstreams: 'Der Zustand einzelner Upstream-KI-Anbieter oder Modelle wird hier nicht gemessen.',
        regions: 'Multiregions-Latenz und kontobezogene Rate-Limits werden hier nicht beobachtet.'
      },
      channelMonitorCta: 'Kanalmonitor öffnen',
      modelPlazaCta: 'Modellpreise ansehen',
      liveChannelsTitle: 'Live-Status der Kanäle & Modelle',
      liveChannelsSubtitle: 'Aktive Prüfungen überwachen Verfügbarkeit, Antwortlatenz und die letzten 60 Checks für öffentliche Gruppen und Hauptmodelle. Klicken Sie auf eine Zeile für Modell-Trends.',
      observedChannels: 'Upstream-Kanal- & Modellprüfungen: Aktive Checks überwachen Erreichbarkeit, Latenz und 7/15/30-Tage-Verfügbarkeit öffentlicher Gruppen.',
      supportCta: 'Problem mit Request ID melden',
      quickstartCta: 'Zurück zum Schnellstart'
    },
    support: {
      documentTitle: 'Support',
      eyebrow: 'Kundensupport',
      title: 'Hilfe erhalten & Request ID teilen',
      subtitle: 'Geben Sie bevorzugt die kopierte Request ID aus der Nutzungsseite an; bei fehlgeschlagenen Anfragen nennen Sie X-Request-ID und X-Client-Request-ID.',
      contactTitle: 'Konfigurierter Support-Kontakt',
      contactConfiguredHint: 'Stammt aus der öffentlichen Betreiberkonfiguration dieser Website.',
      contactEmptyTitle: 'Noch kein öffentlicher Support-Kontakt konfiguriert',
      contactEmptyDescription: 'Der Administrator hat noch keine öffentliche contact_info hinterlegt. Prüfen Sie Konsolen-Ankündigungen oder wenden Sie sich an Ihren Administrator.',
      copyContact: 'Kontakt kopieren',
      copied: 'Kopiert',
      requestIdTitle: 'So finden und kopieren Sie Ihre Request ID',
      requestIdSteps: {
        fromUsageTitle: 'Option 1 — Direkt auf der Nutzungsseite kopieren (Bevorzugt)',
        fromUsageBody: 'Melden Sie sich an, öffnen Sie Nutzung und kopieren Sie die Request ID aus der Zeile (Standard-HTTP meist client:<X-Client-Request-ID>).',
        fromHeaderTitle: 'Option 2 — Bei Fehlern X-Request-ID und X-Client-Request-ID angeben',
        fromHeaderBody: 'Wenn eine Anfrage vor dem Eintrag in der Nutzung fehlschlägt, übermitteln Sie bitte beide Header: X-Request-ID und X-Client-Request-ID.'
      },
      openUsageCta: 'Nutzung öffnen',
      openKeyUsageCta: 'Öffentliche Schlüsselabfrage',
      openStatusCta: 'Dienststatus prüfen',
      helperTitle: 'Support-Zusammenfassung erstellen',
      helperDescription: 'Fügen Sie die Request ID aus Nutzung (oder X-Request-ID & X-Client-Request-ID bei Fehlern), Modell und Hinweis ein.',
      requestIdInputLabel: 'Nutzungs-Request ID (oder X-Client-Request-ID / X-Request-ID)',
      requestIdInputPlaceholder: 'z. B. client:550e8400-e29b-41d4-a716-446655440000',
      modelInputLabel: 'Modell (optional)',
      modelInputPlaceholder: 'z. B. gpt-4o / claude-sonnet-4-5',
      issueInputLabel: 'Was ist passiert? (optional)',
      issueInputPlaceholder: 'HTTP-Statuscode, X-Request-ID (bei Fehler), Fehlermeldung oder Abbruch',
      copySummary: 'Zusammenfassung kopieren',
      summaryCopied: 'Zusammenfassung kopiert',
      channelsLabel: 'Verfügbare Kontaktkanäle',
      operatorNoteLabel: 'Betreiberhinweis',
      openLink: 'Link öffnen',
      sendEmail: 'E-Mail senden',
      selfServiceTitle: 'Verfügbare Selbsthilfe-Links',
      openDocsCta: 'Dokumentation öffnen',
      openHelpCenterCta: 'Hilfecenter',
      copyValue: 'Kopieren',
      timeInputLabel: 'Zeitpunkt (optional)',
      timeInputPlaceholder: 'z. B. 2026-12-01 14:30 UTC',
      fillCurrentTime: 'Aktuelle Zeit',
      clearForm: 'Leeren',
      copyFailed: 'Kopieren fehlgeschlagen — bitte Text manuell markieren und kopieren',
      copyOnlyNote: 'Dieses Hilfsmittel formatiert nur eine Zusammenfassung zum Kopieren und erstellt kein Support-Ticket automatisch.',
      summaryPreviewLabel: 'Vorschau'
    },
    terms: {
      documentTitle: 'Kundenbedingungen & Vereinbarungen',
      eyebrow: 'Richtlinien & Vereinbarungen',
      title: 'Nutzungsbedingungen',
      subtitle: 'Verbindliche Rechtsbedingungen für den Zugang zu und die Nutzung von {siteName}, einschließlich Nutzungsregeln, Abrechnung, Zero Data Retention, Haftungsausschlüssen und Durchsetzung.',
      updatedAt: 'Zuletzt aktualisiert: {date}',
      openDocument: 'Dokument lesen',
      availableDocumentsTitle: 'Vollständige Vertragsdokumente',
      summaryTitle: 'Verbindliche Vereinbarung bei Registrierung und API-Nutzung',
      summaryBody: 'Mit der Registrierung eines Kontos, der Anmeldung, dem Erwerb von Prepaid-Guthaben oder Abonnements sowie dem Aufruf eines API-Endpunkts von {siteName} erklären Sie sich rechtlich verbindlich mit diesen Nutzungsbedingungen sowie unserer Datenschutz- und Zero-Data-Retention-Richtlinie und unserer Rückerstattungsrichtlinie einverstanden.',
      sections: {
        serviceAccount: {
          title: '1. Leistungsumfang & Kontosicherheit',
          body: '{siteName} betreibt ein kommerzielles KI-API-Gateway mit einheitlicher Protokollkompatibilität, Echtzeit-Verbrauchsmessung und Zugriffskontrollen:',
          itemEligibility: 'Sie müssen mindestens 18 Jahre alt (oder in Ihrer Rechtsordnung volljährig) sein und befugt sein, Ihr Unternehmen rechtlich zu verpflichten, wenn Sie im Namen einer juristischen Person handeln.',
          itemSecurity: 'Sie sind allein verantwortlich für den Schutz Ihrer Zugangsdaten, der Zwei-Faktor-Authentifizierung (TOTP/Passkeys) sowie aller unter Ihrem Konto ausgestellten API-Schlüssel und müssen kompromittierte Schlüssel unverzüglich widerrufen.'
        },
        usageRules: {
          title: '2. Produktnutzungsregeln & unzulässiges Verhalten',
          body: 'Der gesamte über {siteName} geleitete API-Verkehr muss strikt rechtmäßig, sicher und regelkonform sein:',
          itemLawful: 'Nutzen Sie den Dienst ausschließlich für rechtmäßige geschäftliche, wissenschaftliche oder Softwareentwicklungszwecke unter Einhaltung aller geltenden lokalen und internationalen Gesetze sowie Exportkontrollvorschriften.',
          itemNoAbuse: 'Es ist strengstens untersagt, rechtswidrige Inhalte, CSAM, extreme Gewalt, Terrorismus, Malware, Phishing, Betrug, Datenschutzverstöße oder Urheberrechts- und Schutzrechtsverletzungen zu erzeugen, zu verbreiten oder zu fördern.',
          itemNoBypass: 'Umgehen Sie niemals Rate-Limits, Nebenläufigkeits- oder Ausgabenlimits, Kontingente oder die Abrechnungsmessung; erstellen Sie keine Mehrfachkonten zum Missbrauch von Testguthaben, führen Sie keine DDoS-Angriffe oder unbefugte Penetrationstests durch, betreiben Sie kein Reverse Engineering und verkaufen Sie Zugangsdaten nicht missbräuchlich weiter.',
          itemUpstream: 'Alle API-Anfragen müssen zudem die Nutzungsrichtlinien und Sicherheitsvorgaben der jeweils zugrunde liegenden Upstream-KI-Modellanbieter einhalten.'
        },
        billingRefunds: {
          title: '3. Abrechnung, Prepaid-Guthaben & Rückerstattungen',
          body: '{siteName} bietet eine transparente Echtzeit-Verbrauchsmessung und nachvollziehbare Abrechnung für alle verfügbaren Modelle:',
          itemPricing: 'Token-Tarife (Input, Output und Cache) sowie Pro-Anfrage-Preise werden offen ausgewiesen und bei Abschluss jeder Anfrage automatisch abgerechnet.',
          itemPayment: 'Online-Zahlungen werden sicher über PCI-konforme Zahlungsdienstleister oder einen autorisierten Merchant of Record abgewickelt; anfallende Steuern werden beim Checkout ausgewiesen und elektronische Zahlungsbelege (Payment Receipts) stehen im Konto zum Download bereit.',
          itemRefunds: 'Rückerstattungen für ungenutztes Prepaid-Guthaben und Doppelbelastungen richten sich ausschließlich nach unserer Rückerstattungsrichtlinie. Verbrauchtes Guthaben, Aktionsguthaben und mit Verstößen verbundene Beträge sind nicht erstattungsfähig.',
          refundPolicyCta: 'Vollständige Rückerstattungsrichtlinie lesen'
        },
        privacyZdr: {
          title: '4. Datenschutz & Zero Data Retention (ZDR)',
          body: '{siteName} ist als datenschutzorientiertes Pass-Through-API-Gateway konzipiert:',
          itemZeroRetention: 'API-Prompts, Systemanweisungen, Tool-Aufrufe und generierte Antworten werden nur im Arbeitsspeicher gestreamt, niemals dauerhaft protokolliert und niemals zum Training von KI-Modellen verwendet.',
          itemMetadata: 'Es werden ausschließlich minimale inhaltsfreie Betriebs- und Abrechnungsmetadaten (Zeitstempel, Modell-ID, Token-Anzahl, USD-Betrag, HTTP-Status, Request-ID und flüchtige Sicherheitstelemetrie) erfasst; DSGVO-Datenexport und Kontolöschung stehen im Profil per Self-Service bereit.',
          privacyPolicyCta: 'Vollständige Datenschutz- & ZDR-Richtlinie lesen'
        },
        disclaimers: {
          title: '5. Verfügbarkeit, Gewährleistungsausschluss & Haftungsbeschränkung',
          body: 'Bitte beachten Sie die für {siteName} geltenden Betriebs- und Haftungsgrenzen:',
          itemAsIs: 'Die Plattform und alle API-Endpunkte werden strikt „WIE BESEHEN“ (AS IS) und „NACH VERFÜGBARKEIT“ (AS AVAILABLE) ohne ausdrückliche, stillschweigende oder gesetzliche Gewährleistung für Marktgängigkeit, Eignung für einen bestimmten Zweck, Rechtsmängelfreiheit oder unterbrechungsfreien Betrieb bereitgestellt.',
          itemAiOutput: 'KI-Modelle arbeiten probabilistisch und können fehlerhafte oder unbeabsichtigte Ergebnisse liefern. Wir übernehmen keine Gewähr für Richtigkeit, Rechtmäßigkeit oder Eignung KI-generierter Inhalte; Sie müssen Ergebnisse vor dem produktiven, medizinischen, rechtlichen oder finanziellen Einsatz eigenständig prüfen.',
          itemUpstreamOutage: 'Wir haften nicht für Verzögerungen, Drosselungen, Modellabkündigungen, Ausfälle von Upstream-Anbietern, geplante Wartungen, Netzwerkstörungen oder höhere Gewalt außerhalb unseres zumutbaren Einflussbereichs.',
          itemLiabilityCap: 'Soweit gesetzlich zulässig, schließen wir indirekte, zufällige oder Folgeschäden sowie entgangenen Gewinn aus; unsere gesamte kumulierte Haftung ist auf die von Ihnen in den 12 Monaten vor dem Schadensereignis tatsächlich gezahlten Entgelte (oder 100 USD, falls keine Zahlungen erfolgten) bzw. das gesetzlich zulässige Mindestmaß begrenzt.'
        },
        userBreach: {
          title: '6. Vertragsverletzung, Durchsetzung & Freistellung',
          body: 'Zum Schutz der Plattformintegrität und Zahlungs-Compliance setzt {siteName} Verstöße konsequent durch:',
          itemEnforcement: 'Bei festgestellten oder begründet vermuteten Verstößen gegen diese Bedingungen, Missbrauch, rechtswidrigen Handlungen oder Zahlungsbetrug können wir ohne Vorankündigung sofort den Datenverkehr drosseln, API-Schlüssel widerrufen, Guthaben zur Prüfung einfrieren oder Ihr Konto sperren bzw. dauerhaft kündigen — ohne Rückerstattung verstoßbezogener Beträge.',
          itemChargeback: 'Die Einleitung unberechtigter oder treuwidriger Rückbuchungen (Chargebacks) nach dem Verbrauch von API-Guthaben stellt eine wesentliche Vertragsverletzung dar und führt zur sofortigen Kontosperrung, Schlüsselwiderruf, Guthabenrückforderung sowie zur Übermittlung vollständiger Nutzungsprotokolle und Belege an die Zahlungsnetzwerke.',
          itemAccountability: 'Sie tragen die volle rechtliche und finanzielle Verantwortung für sämtliche API-Anfragen, Inhalte, nachgelagerte Anwendungen und Kosten, die über Ihr Konto und Ihre API-Schlüssel entstehen.',
          itemIndemnification: 'Sie verpflichten sich, die Plattform, ihre Betreiber und verbundenen Unternehmen von sämtlichen Ansprüchen Dritter, behördlichen Bußgeldern, Vertragsstrafen von Upstream-Anbietern, Schäden und angemessenen Rechtsverteidigungskosten freizustellen, die aus Ihrem Verstoß, Ihrer rechtswidrigen Nutzung oder einer Rechtsverletzung entstehen.'
        },
        ipChanges: {
          title: '7. Geistiges Eigentum, Änderungen & Streitbeilegung',
          body: 'Für Eigentumsrechte, Bedingungsänderungen und Streitigkeiten bei {siteName} gilt Folgendes:',
          itemOwnership: 'Sie behalten sämtliche Rechte an Ihren Eingabe-Prompts und den für Sie generierten Ausgaben im Rahmen des geltenden Rechts und der Bedingungen der Upstream-Anbieter; sämtliche Rechte an Plattform-Software, Benutzeroberfläche, Marken und Dokumentation verbleiben ausschließlich bei der Plattform und ihren Lizenzgebern.',
          itemModifications: 'Über wesentliche Änderungen informieren wir vorab per Website-Hinweis, E-Mail oder aktualisiertem Gültigkeitsdatum; die fortgesetzte Nutzung nach Inkrafttreten gilt als Zustimmung.',
          itemDisputes: 'Die Parteien bemühen sich bei Streitigkeiten zunächst nach Treu und Glauben um eine gütliche Einigung über die offiziellen Support-Kanäle, bevor förmliche Verfahren nach dem anwendbaren Recht am Sitz des Betreibers eingeleitet werden.'
        }
      },
      contactNoteTitle: 'Fragen zu Bedingungen oder Abrechnung?',
      contactNoteEmpty: 'Öffentliche Betreiber-Kontaktdaten sind noch nicht konfiguriert.',
      corePoliciesTitle: 'Datenschutz- und Rückerstattungsrichtlinien',
      privacyCardHint: 'Zero Data Retention für Prompts und Antworten',
      refundCardHint: 'Erstattungsbedingungen & Self-Service für ungenutztes Guthaben',
      backToQuickstart: 'Schnellstart-Anleitung',
      goToSupport: 'Support',
      goToLogin: 'Anmelden'
    },
    privacy: {
      documentTitle: 'Datenschutz- und Zero-Data-Retention-Richtlinie',
      eyebrow: 'Datenschutz & Datenverarbeitung',
      title: 'Datenschutz- und Zero-Data-Retention-Richtlinie',
      subtitle: 'Wie {siteName} API-Datenverkehr, Abrechnungs-Metadaten und Kontodaten mit strikter Zero Data Retention für Inferenzdaten verarbeitet.',
      zdrHighlightTitle: 'Zero Data Retention für API-Prompts und Antworten',
      zdrHighlightBody: '{siteName} speichert Ihre API-Prompts, Systemanweisungen oder Modellantworten nicht dauerhaft in Protokollen und verwendet Kundendaten niemals zum Trainieren von KI-Modellen.',
      sections: {
        noStorage: {
          title: '1. Was wir nicht speichern oder für Training verwenden',
          body: '{siteName} arbeitet als datenschutzfreundliches Pass-Through-API-Gateway für Entwickler:',
          itemPrompts: 'Prompts, Chat-Nachrichten, Tool-Aufrufe und generierte Antworten werden nur im Arbeitsspeicher gestreamt und direkt nach der Zustellung verworfen.',
          itemTraining: 'Kunden-Inferenzdaten werden niemals für Modelltraining, Fine-Tuning oder Datensatzerstellung aufbewahrt.',
          itemTransit: 'Der gesamte API-Verkehr zwischen Ihrer Anwendung, unserem Gateway und Upstream-Modellanbietern ist per TLS verschlüsselt.'
        },
        metadataLogged: {
          title: '2. Protokollierte Abrechnungs- und Betriebsmetadaten',
          body: 'Für genaue Abrechnung, Rate-Limits und Fehleranalyse erfassen wir ausschließlich minimale inhaltsfreie Metadaten:',
          itemUsage: 'Zeitstempel, Modell-ID, API-Key-Referenz, Eingabe-/Ausgabe-/Cache-Tokenzahlen und abgerechnete USD-Kosten.',
          itemDiagnostics: 'HTTP-Statuscode, Latenz und nachverfolgbare Request-ID (X-Client-Request-ID / X-Request-ID) für Support-Anfragen.',
          itemSecurity: 'Kurzfristige IP- und Missbrauchsschutz-Telemetrie zum Schutz der Verfügbarkeit und Durchsetzung konfigurierter ACLs.'
        },
        accountBilling: {
          title: '3. Konto-, Abrechnungs- und Zahlungsinformationen',
          body: 'Beim Erstellen eines Kontos oder Aufladen von Guthaben bei {siteName} speichern wir nur die für den Betrieb erforderlichen Angaben:',
          itemProfile: 'Konto-E-Mail, Anmeldeverknüpfungen, optionales Rechnungsprofil (Name/Firma, Adresse, Land, USt-IdNr.) ausschließlich für Zahlungsbelege sowie Bestellhistorie.',
          itemProcessors: 'Kartendaten und sensible Zahlungsinformationen werden direkt von PCI-konformen Zahlungsanbietern (z. B. Stripe, Airwallex) verarbeitet und niemals auf unseren Servern gespeichert.'
        },
        upstreamSecurity: {
          title: '4. Upstream-KI-Anbieter und Sicherheitskontrollen',
          body: 'Über {siteName} geroutete Anfragen werden an kommerzielle KI-API-Endpunkte weitergeleitet. Schützen Sie Ihren Workspace zusätzlich mit eingeschränkten API-Keys, Ausgabenlimits, 2FA (TOTP) und Passkeys.'
        },
        cookies: {
          title: '5. Nur technisch notwendige Cookies',
          body: '{siteName} verwendet ausschließlich technisch notwendige Cookies und lokalen Speicher für Sitzungen, Sicherheit, Design und Sprache. Wir setzen keine Werbe-Tracker von Drittanbietern ein.'
        },
        dataRights: {
          title: '6. Ihre Kontrollmöglichkeiten & DSGVO-Self-Service',
          body: 'Sie können Ihr Abrechnungsprofil im Profil aktualisieren, API-Keys sofort widerrufen oder den {siteName}-Support bei Datenschutzfragen kontaktieren.',
          gdprSelfService: 'Gemäß DSGVO können Sie direkt in Ihren Profileinstellungen eine maschinenlesbare JSON-Kopie Ihrer Kontodaten exportieren oder Ihr Konto dauerhaft löschen.',
          managePrivacyCta: 'Datenschutz- & Datenkontrollen im Profil öffnen'
        }
      },
      contactTitle: 'Anfragen zu Datenschutz & Datensicherheit',
      discordSupport: 'Discord-Support'
    },
    refundPolicy: {
      documentTitle: 'Rückerstattungsrichtlinie',
      eyebrow: 'Abrechnung & Rückerstattungen',
      title: 'Rückerstattungsrichtlinie',
      subtitle: 'Klare, transparente Regeln für Rückerstattungen ungenutzten Guthabens, Self-Service-Anträge und Bearbeitungszeiten bei {siteName}.',
      summaryTitle: 'Faire Rückerstattungen für ungenutztes Prepaid-Guthaben',
      summaryBody: 'Ungenutztes Prepaid-Guthaben bei {siteName} kann bei unterstützten Zahlungsmethoden über Ihre Bestellseite mit sofortiger Betragsberechnung auf die ursprüngliche Zahlungsmethode erstattet werden.',
      sections: {
        eligibility: {
          title: '1. Erstattungsfähige Fälle',
          body: 'Sie können in folgenden Fällen eine Rückerstattung beantragen:',
          itemUnused: 'Ungenutztes Prepaid-Guthaben aus abgeschlossenen Aufladungen über erstattungsfähige Zahlungsmethoden (z. B. Stripe).',
          itemDuplicate: 'Versehentliche Doppelabbuchungen oder nachgewiesene Abrechnungsfehler.',
          itemPartial: 'Teilerstattungen werden unterstützt, wenn nur ein Teil einer Aufladung verbraucht wurde – die Berechnung berücksichtigt automatisch Ihr verbleibendes Guthaben.'
        },
        exclusions: {
          title: '2. Nicht erstattungsfähige Posten',
          itemConsumed: 'Bereits durch API-Anfragen und Token-Nutzung verbrauchtes Guthaben.',
          itemBonus: 'Aktionsguthaben, Aufladeboni, Empfehlungsprämien und eingelöste Gutscheincodes.',
          itemAbuse: 'Guthaben von Konten, die wegen Betrugs, Chargeback-Missbrauchs oder Verstoßes gegen die Bedingungen gesperrt wurden.'
        },
        selfService: {
          title: '3. Self-Service-Rückerstattungsablauf',
          body: 'Erstattungsfähige Guthabenbestellungen können direkt in der Konsole erstattet werden:',
          step1: 'Melden Sie sich an und öffnen Sie Meine Bestellungen im Dashboard.',
          step2: 'Klicken Sie bei einer geeigneten abgeschlossenen Bestellung auf Rückerstattung anfordern, um die sofortige Erstattungsberechnung zu prüfen.',
          step3: 'Geben Sie einen kurzen Grund an und bestätigen Sie. Das ungenutzte Guthaben wird abgezogen und der Betrag auf die ursprüngliche Zahlungsmethode erstattet.'
        },
        processing: {
          title: '4. Bearbeitungszeiten & Zahlungsmethoden',
          body: 'Genehmigte Karten-/Stripe-Erstattungen werden sofort eingeleitet und erscheinen je nach Bank meist innerhalb von 5–10 Werktagen. Krypto- (USDT) oder manuelle Zahlungen erfordern ggf. eine Support-Prüfung.'
        },
        disputes: {
          title: '5. Abrechnungsfragen & Streitfälle',
          body: 'Bei unerwarteten Abbuchungen oder Fragen zu einer Bestellung bei {siteName} wenden Sie sich bitte zuerst an unseren Support oder öffnen Sie ein Ticket, bevor Sie eine Rückbuchung bei Ihrer Bank veranlassen.'
        }
      },
      openOrdersCta: 'Zu Meine Bestellungen',
      contactTitle: 'Abrechnungs- und Erstattungs-Support'
    },
    tokushoho: {
      documentTitle: 'Angaben nach japanischem Handelsrecht (Tokushoho)',
      eyebrow: 'Gesetzliche Angaben (Japan)',
      title: '特定商取引法に基づく表記',
      subtitle: 'Gesetzliche Handelsangaben für Kunden in Japan, die {siteName} nutzen.',
      fields: {
        seller: 'Betreiber',
        serviceName: 'Dienstname',
        address: 'Geschäftsadresse',
        contact: 'Kontakt / Support',
        price: 'Preise',
        priceValue: 'Pro Modell und Plan in USD in der Modell-Plaza und auf der Aufladeseite angezeigt',
        additionalFees: 'Zusätzliche Gebühren',
        additionalFeesValue: 'Internet- und Kommunikationskosten trägt der Kunde; etwaige Zahlungsgebühren werden vor dem Checkout angezeigt.',
        paymentMethods: 'Zahlungsmethoden',
        paymentMethodsValue: 'Kredit-/Debitkarten (Stripe inkl. Apple Pay / Google Pay / JCB sofern aktiviert) sowie weitere beim Checkout angezeigte Methoden.',
        paymentTiming: 'Zahlungszeitpunkt',
        paymentTimingValue: 'Vorauszahlung bei Guthabenaufladung oder Abonnement; Auto Top-Up belastet automatisch unter dem festgelegten Schwellenwert.',
        deliveryTiming: 'Bereitstellung',
        deliveryTimingValue: 'API-Guthaben und Abonnements werden sofort nach Zahlungsbestätigung bereitgestellt.',
        returns: 'Stornierung & Rückerstattung',
        returnsValue: 'Ungenutztes Prepaid-Guthaben kann gemäß unserer Rückerstattungsrichtlinie erstattet werden.',
        disclosedUponRequest: 'Wird auf Anfrage über unsere Support-E-Mail unverzüglich mitgeteilt.',
        contactViaSupport: 'Bitte kontaktieren Sie uns über die Support-Seite.'
      }
    },
    partners: {
      documentTitle: "Partner- & Reseller-Programm",
      eyebrow: "Partner- & Reseller-Programm",
      title: "Skalieren Sie Ihr KI-API-Geschäft mit {siteName}",
      subtitle: "Wir arbeiten mit API-Resellern, Relay-Betreibern, Entwickler-Communities, KI-SaaS-Studios und Systemintegratoren zusammen. Bieten Sie nativen Multi-Modell-Zugang mit transparenter Preisgestaltung, Live-Monitoring, Zero Data Retention (ZDR) und direktem Engineering-Support.",
      applyTicketCta: "Per Support-Ticket bewerben",
      applyEmailCta: "E-Mail an {email}",
      ticketSubject: "Partner- & Reseller-Kooperationsanfrage",
      quickOverviewTitle: "Programm-Highlights",
      highlights: {
        protocols: "Native OpenAI-, Anthropic- und Gemini-kompatible Endpunkte",
        stability: "Live-Kanalüberwachung und redundantes Multi-Upstream-Routing",
        privacy: "Strikte Zero Data Retention (ZDR) für Prompts und Antworten",
        support: "Persönliches 1-zu-1-Onboarding und direkter Ticket-Support"
      },
      tracksTitle: "Für wen sich das Programm eignet",
      tracksSubtitle: "Ob API-Distribution, Entwickler-Community oder Kundenintegration – wir passen das Onboarding an Ihr Geschäftsmodell an.",
      tracks: {
        resellers: {
          title: "API-Reseller & Relay-Kanäle",
          description: "Verbinden Sie eine verlässliche Multi-Modell-Versorgung mit planbarem Routing und transparenter Verbrauchsmessung."
        },
        creators: {
          title: "Communities, KOLs & Trainer",
          description: "Empfehlen Sie ein schnelles Entwickler-Gateway in Coding-Communities, Technik-Blogs und Schulungen."
        },
        studios: {
          title: "KI-App- & SaaS-Studios",
          description: "Betreiben Sie Kundenprojekte und Multi-Tenant-SaaS über ein zentrales Gateway mit getrennten API-Schlüsseln."
        },
        integrators: {
          title: "Systemintegratoren & Agenturen",
          description: "Integrieren Sie Frontier-LLMs, Coding-, Bild- und Tool-Endpunkte mit reaktionsschneller technischer Begleitung."
        }
      },
      advantagesTitle: "Warum eine Partnerschaft mit {siteName}",
      advantagesSubtitle: "Entwickelt für Produktionslast, klare Abläufe und langfristige Kundenbindung.",
      advantages: {
        unifiedApi: {
          title: "Einheitliche Multi-Modell-Kompatibilität",
          description: "Claude, GPT, DeepSeek, Gemini, GLM, Kimi und MiniMax über native OpenAI- und Anthropic-Protokolle – nahtlos mit Claude Code, Cursor, Cline, OpenCode und Codex CLI."
        },
        pricing: {
          title: "Wettbewerbsfähige, transparente Preise",
          description: "Öffentliche Modellgruppen-Preise und Echtzeit-Abrechnung ohne versteckte Plattformgebühren."
        },
        monitoring: {
          title: "Live-Transparenz der Kanalqualität",
          description: "Echtzeit-Statusseite und automatisches Failover halten Latenzen stabil und vereinfachen den Betrieb."
        },
        privacy: {
          title: "Zero Data Retention als Standard",
          description: "Pass-Through-Architektur ohne Speicherung oder Training auf Prompts und Antworten Ihrer Endkunden."
        },
        management: {
          title: "Projekt-Schlüssel & klare Verbrauchsdaten",
          description: "Getrennte API-Keys pro Projekt oder Kunde sowie Echtzeit-Protokolle für eine saubere Abrechnung."
        },
        engineeringSupport: {
          title: "Schneller Technik-Support per Request ID",
          description: "Direkte Online-Tickets mit Request-ID-Diagnose verkürzen Integration und Fehleranalyse deutlich."
        }
      },
      benefitsTitle: "Partner-Vorteile",
      benefitsSubtitle: "Konditionen werden 1-zu-1 passend zu Ihrem Vertriebsmodell und Traffic-Profil abgestimmt.",
      benefits: {
        tailoredPlan: {
          title: "Individuelle Kooperationsmodelle",
          description: "Flexible Strukturen für Reselling, Kanalversorgung oder Empfehlungen, die mit Ihrem Wachstum skalieren."
        },
        priorityRouting: {
          title: "Persönliche Integrations- & Routing-Begleitung",
          description: "Unterstützung bei Modellgruppen-Auswahl, Protokollkompatibilität, Caching und Parallelitätsplanung."
        },
        transparentBilling: {
          title: "Volle Self-Service-Transparenz",
          description: "Detaillierte Anfrageprotokolle, Guthabenverläufe und nachvollziehbare Abrechnungsansichten."
        },
        enablement: {
          title: "Einsatzbereite Entwickler-Dokumentation",
          description: "Nutzen Sie Schnellstart-Anleitungen, SDK-Beispiele und öffentliche Modellpreise direkt für Ihre Kunden."
        }
      },
      processTitle: "Onboarding-Ablauf",
      processSubtitle: "In vier klaren Schritten von der Anfrage bis zum Produktivbetrieb.",
      process: {
        step1: {
          title: "Anfrage einreichen",
          description: "Öffnen Sie ein vorausgefülltes Support-Ticket oder senden Sie eine E-Mail mit einer kurzen Beschreibung Ihres Vorhabens."
        },
        step2: {
          title: "1-zu-1-Abstimmung",
          description: "Wir klären gewünschte Modelle, Protokolle und den passenden Partnerschaftsrahmen."
        },
        step3: {
          title: "Integration & Prüfung",
          description: "Einrichtung von Schlüsseln und Gruppen sowie Test von Streaming, Prompt-Caching und Tool-Calls."
        },
        step4: {
          title: "Go-Live & laufender Support",
          description: "Start im Produktivbetrieb mit Live-Monitoring, technischem Ticket-Support und Wachstumsperspektive."
        }
      },
      contactTitle: "Bereit für eine Partnerschaft?",
      contactSubtitle: "Melden Sie sich per Online-Ticket (am schnellsten) oder per Geschäfts-E-Mail direkt beim {siteName}-Team.",
      ticketCardTitle: "Online-Support-Ticket",
      ticketCardDescription: "Füllt den Betreff für Partneranfragen automatisch aus, damit Sie Antworten direkt in der Konsole verfolgen können.",
      emailCardTitle: "Geschäfts-E-Mail",
      emailCardDescription: "Lieber per E-Mail? Senden Sie uns Ihre Kooperationsanfrage direkt zu.",
      checklistTitle: "Hilfreiche Angaben für Ihre Anfrage",
      checklistHint: "Mit diesen vier Punkten können wir bereits in der ersten Antwort konkret werden:",
      copyTemplateCta: "Vorlage kopieren",
      checklist: {
        role: "Partnertyp (Reseller, Relay-Betreiber, Community/KOL, SaaS-Studio oder Integrator)",
        models: "Wichtigste Modelle & Protokolle (z. B. Claude, GPT, DeepSeek, Gemini, OpenAI/Anthropic SDK)",
        scenario: "Einsatzszenario & Zielgruppe (Coding-Tools, API-Distribution, SaaS-Backend, Community usw.)",
        contact: "Bevorzugter Kontaktweg & Zeitzone (E-Mail, Konsolen-Konto o. Ä.)"
      },
      faqTitle: "Häufige Fragen",
      faq: {
        who: {
          question: "Wer kann sich für das Partnerprogramm bewerben?",
          answer: "API-Reseller, Relay-Plattformen, Entwickler-Communities, technische Autoren, KI-SaaS-Studios und Integratoren mit rechtmäßigen kommerziellen oder Entwickler-Anwendungsfällen."
        },
        protocols: {
          question: "Welche Protokolle und Entwickler-Tools werden unterstützt?",
          answer: "Standard-OpenAI-kompatible APIs, native Anthropic-Messages-Endpunkte und Gemini-Endpunkte – kompatibel mit Claude Code, Cursor, Cline, Roo Code, OpenCode, Codex CLI und eigenen SDKs."
        },
        terms: {
          question: "Wie werden Konditionen und Abrechnung abgestimmt?",
          answer: "Da Reseller, SaaS-Teams und Communities unterschiedlich arbeiten, vereinbaren wir konkrete Konditionen und Abrechnungsdetails 1-zu-1 nach Prüfung Ihrer Anfrage."
        },
        privacy: {
          question: "Wie werden Datenschutz und Stabilität für Endkunden gesichert?",
          answer: "Unser Gateway arbeitet nach strikter Zero Data Retention (ZDR) ohne Speicherung für Training, ergänzt durch Live-Monitoring und Request-ID-Diagnose."
        }
      }
    }
  },
  blog: {
    title: 'Blog',
    description: 'Produkt-Updates, KI-Engineering-Notizen, Benchmarks und Integrationsleitfäden von unserem Team.',
    readMore: 'Artikel lesen',
    publishedAt: 'Veröffentlicht am {date}',
    backToList: 'Zurück zum Blog',
    onThisPage: 'Auf dieser Seite',
    emptyTitle: 'Noch keine veröffentlichten Artikel',
    emptyDescription: 'Veröffentlichte Beiträge erscheinen hier, sobald sie verfügbar sind.',
    emptyPageTitle: 'Keine Artikel auf dieser Seite',
    backToFirstPage: 'Zur ersten Seite',
    notFoundTitle: 'Artikel nicht gefunden',
    notFoundDescription: 'Dieser Beitrag wurde möglicherweise zurückgezogen, verschoben oder entfernt.',
    unavailableTitle: 'Blog nicht verfügbar',
    unavailableDescription: 'Der aktuelle Betriebsmodus schränkt den öffentlichen Zugriff auf Blog-Artikel ein.',
    loadFailedTitle: 'Blog konnte nicht geladen werden',
    loadFailedDescription: 'Bitte prüfen Sie Ihre Verbindung und versuchen Sie es erneut.',
    retry: 'Erneut versuchen',
    prevPage: 'Zurück',
    nextPage: 'Weiter',
    pageOf: 'Seite {page} von {total}',
    totalPosts: '{count} Artikel',
    translation: {
      title: 'Artikelübersetzungen',
      hint: 'Bilibili Index-Translate übersetzt Titel, Zusammenfassung und Markdown-Text im Hintergrund und erstellt einen Link pro Sprache. Die Übersetzungen erscheinen, sobald das Original veröffentlicht ist.',
      source: 'Originalsprache',
      queue: 'Auswahl übersetzen',
      selectAll: 'Alle auswählen',
      selectNone: 'Auswahl aufheben',
      missing: 'Nicht übersetzt',
      queued: 'In Warteschlange',
      running: 'Wird übersetzt',
      ready: 'Bereit zur Veröffentlichung',
      live: 'Veröffentlicht',
      stale: 'Original aktualisiert',
      failed: 'Übersetzung fehlgeschlagen',
      retrying: 'Warten auf Wiederholung',
      open: 'Übersetzung lesen',
      statusFailed: 'Der Übersetzungsstatus konnte nicht geladen werden.',
      queuedToast: 'Anfrage gesendet. Der Editor kann geschlossen werden.',
    },
    editorial: {
      mastheadLabel: 'Das Blog',
      mastheadHeadline: 'Notizen & Releases.',
      latestLabel: 'Neueste',
      subscribeRss: 'Per RSS abonnieren',
      rssFeed: 'RSS-Feed',
      coverStory: 'Titelgeschichte',
      readStory: 'Beitrag lesen',
      moreStories: 'Weitere Beiträge',
      publishedLabel: 'Veröffentlicht',
      readingLabel: 'Lesezeit',
      readingMinutes: '{minutes} Min.',
      copyLink: 'Link kopieren',
      copiedLink: 'Kopiert',
      allPosts: 'Alle Beiträge',
      keepReading: 'Weiterlesen',
      backPagesDocsLabel: 'Dokumentation',
      backPagesDocsTitle: 'Leitfäden, API-Referenz und Einrichtungshinweise für die Arbeit mit {siteName}.',
      backPagesDocsAction: 'Dokumentation ansehen',
      backPagesSupportLabel: 'Support',
      backPagesSupportTitle: 'Fragen, Servicestatus und direkte Hilfe für Teams mit {siteName}.',
      backPagesSupportAction: 'Zum Support',
      backPagesSubscribeLabel: 'Abonnieren',
      backPagesSubscribeBody: 'Neue Beiträge direkt im Feedreader bei Veröffentlichung. Kein Konto, keine Mailingliste.',
      backPagesQuickstartPrompt: 'Neu bei {siteName}?',
      backPagesQuickstartAction: 'Schnellstart lesen'
    }
  },
  profile: {
    balanceNotify: {
      webhookUrl: 'Webhook-Benachrichtigungs-URL (Discord / Slack / Custom JSON)',
      webhookUrlHint: 'Optionaler öffentlicher HTTPS-Webhook, der Discord-/Slack-kompatible JSON-Warnungen sendet, wenn Ihr Guthaben unter den Schwellenwert fällt. Leer lassen zum Deaktivieren.',
      webhookUrlPlaceholder: 'https://discord.com/api/webhooks/... oder https://hooks.slack.com/services/...',
      webhookUrlInvalid: 'Bitte geben Sie eine gültige http://- oder https://-Webhook-URL ein.',
      webhookUrlTooLong: 'Die Webhook-URL darf maximal 500 Zeichen lang sein.',
      webhookSaved: 'Webhook-Benachrichtigungs-URL gespeichert',
      webhookCleared: 'Webhook-Benachrichtigungs-URL entfernt',
      webhookTestButton: 'Testwarnung senden',
      webhookTesting: 'Wird gesendet...',
      webhookTestSuccess: 'Test-Webhook-Warnung erfolgreich zugestellt',
      webhookTestFailed: 'Test-Webhook-Warnung konnte nicht zugestellt werden'
    },
    gdpr: {
      title: 'Datenschutz & Datenkontrolle (DSGVO)',
      description: 'Laden Sie eine portable JSON-Kopie Ihrer Kontodaten herunter oder löschen Sie Ihr Konto dauerhaft.',
      exportTitle: 'Meine Kontodaten exportieren',
      exportDescription: 'Lädt ein JSON-Archiv mit Profil, Abrechnungsdaten, verknüpften Identitäten, maskierten API-Key-Metadaten, Bestellungen und Team-Mitgliedschaften herunter (ohne Passwörter/Secrets).',
      exportButton: 'Meine Daten exportieren (JSON)',
      exporting: 'Exportiere...',
      exportSuccess: 'Kontodaten-Export heruntergeladen',
      deleteTitle: 'Konto löschen',
      deleteDescription: 'Deaktiviert Ihr Konto dauerhaft, widerruft alle API-Schlüssel und entfernt gespeicherte Zahlungsmethoden. Dies kann nicht rückgängig gemacht werden.',
      deleteButton: 'Konto löschen',
      deleteModalTitle: 'Konto dauerhaft löschen',
      deleteWarning: 'Alle Ihre API-Schlüssel werden sofort widerrufen, Auto-Top-Up-Karten entfernt und Ihr Konto dauerhaft deaktiviert.',
      confirmEmailLabel: 'Geben Sie Ihre Konto-E-Mail zur Bestätigung ein',
      confirmEmailPlaceholder: 'Exakte E-Mail-Adresse eingeben',
      passwordLabel: 'Aktuelles Passwort (optional für reine OAuth-Konten)',
      passwordPlaceholder: 'Aktuelles Passwort eingeben',
      confirmDeleteButton: 'Kontolöschung bestätigen',
      deleting: 'Lösche...',
      deleteSuccess: 'Ihr Konto wurde gelöscht',
      adminForbidden: 'Administrator-Konten können nicht selbst gelöscht werden.',
      teamOwnershipActive: 'Bitte löschen oder übertragen Sie Teams mit weiteren aktiven Mitgliedern vor der Kontolöschung.',
      emailMismatch: 'Die eingegebene E-Mail stimmt nicht mit Ihrem Konto überein.'
    },
    trialCredit: {
      claimableTitle: 'Kostenloses Testguthaben verfügbar',
      claimableDescription: 'Verknüpfen Sie unten {providers}, um automatisch bis zu ${amount} USD kostenloses Testguthaben zu erhalten.',
      claimedBadge: 'Testguthaben erhalten',
      claimedDescription: 'Sie haben insgesamt ${amount} USD Testguthaben auf diesem Konto erhalten.',
      allowedGroupsHint: 'Testguthaben kann nur in festgelegten Gruppen verwendet werden: {groups}.'
    }
  },
  teams: {
    title: 'Team-Workspaces',
    subtitle: 'Teilen Sie ein gemeinsames USD-Guthaben im Team mit individuellen Ausgabenlimits und Nutzungszuordnung.',
    createTeam: 'Team erstellen',
    createModalTitle: 'Team-Workspace erstellen',
    createSuccess: 'Team-Workspace erstellt',
    teamName: 'Teamname',
    teamNamePlaceholder: 'z. B. Acme AI Engineering',
    monthlyBudget: 'Monatliches Team-Budget (USD)',
    monthlyBudgetHint: 'Optionales monatliches Team-Ziel in USD (0 = unbegrenzt).',
    unlimited: 'Unbegrenzt',
    sharedBalance: 'Gemeinsames Guthaben',
    membersCount: '{count} Mitglieder',
    empty: {
      title: 'Zusammenarbeit mit einem gemeinsamen USD-Guthaben',
      description: 'Erstellen Sie einen schlanken Team-Workspace, damit Teammitglieder API-Schlüssel aus einem zentralen Guthaben mit individuellen Limits nutzen können.',
      featurePool: 'Ein gemeinsames USD-Guthaben direkt über das Owner-Konto',
      featureCaps: 'Automatische USD-Ausgabenlimits pro Mitglied auf jedem Team-Schlüssel',
      featureUsage: 'Anfragen, Tokens, abgerechnete Kosten und Ersparnis pro Mitglied',
      cta: 'Erstes Team erstellen'
    },
    roles: {
      owner: 'Eigentümer',
      admin: 'Admin',
      member: 'Mitglied'
    },
    tabs: {
      members: 'Mitglieder & Einladungen',
      keys: 'Team-API-Schlüssel',
      usage: 'Nutzung & Ersparnis'
    },
    settings: {
      button: 'Team-Einstellungen',
      title: 'Team-Einstellungen',
      saveSuccess: 'Team-Einstellungen aktualisiert',
      dangerTitle: 'Gefahrenbereich',
      dangerDesc: 'Das Löschen dieses Teams widerruft dauerhaft alle Team-API-Schlüssel und offenen Einladungen. Nutzungsprotokolle bleiben erhalten.',
      deleteButton: 'Team löschen',
      deleteConfirm: 'Möchten Sie „{name}“ wirklich löschen? Alle Team-API-Schlüssel werden sofort widerrufen.',
      deleteSuccess: 'Team gelöscht'
    },
    members: {
      title: 'Teammitglieder',
      member: 'Mitglied',
      role: 'Rolle',
      budgetLimit: 'Ausgabenlimit (USD)',
      joinedAt: 'Beigetreten',
      actions: 'Aktionen',
      editBudget: 'Mitglied bearbeiten',
      updateSuccess: 'Mitglied aktualisiert',
      remove: 'Entfernen',
      removeConfirm: '{name} aus diesem Team entfernen? Dessen Team-API-Schlüssel werden widerrufen.',
      removeSuccess: 'Mitglied aus Team entfernt',
      leave: 'Team verlassen',
      leaveConfirm: '„{name}“ verlassen? Ihre Team-API-Schlüssel werden widerrufen.',
      leaveSuccess: 'Sie haben das Team verlassen',
      you: 'Sie'
    },
    invites: {
      title: 'Mitglied einladen',
      email: 'E-Mail des Teammitglieds',
      emailPlaceholder: "teammate{'@'}company.com",
      role: 'Rolle',
      budgetLimit: 'Ausgabenlimit (USD)',
      budgetLimitHint: '0 = unbegrenzt im Team-Guthaben',
      send: 'Einladungslink erstellen',
      createdSuccess: 'Einladung erstellt — kopieren und teilen Sie den Link',
      pendingTitle: 'Offene Einladungen',
      empty: 'Keine offenen Einladungen.',
      expiresAt: 'Läuft ab: {date}',
      copyLink: 'Link kopieren',
      linkCopied: 'Einladungslink kopiert',
      revoke: 'Widerrufen',
      revokedSuccess: 'Einladung widerrufen'
    },
    keys: {
      title: 'Team-API-Schlüssel',
      description: 'Team-API-Schlüssel nutzen das gemeinsame Guthaben und erzwingen das USD-Limit jedes Mitglieds.',
      create: 'Team-Schlüssel erstellen',
      createModalTitle: 'Team-API-Schlüssel erstellen',
      name: 'Schlüsselname',
      namePlaceholder: 'z. B. Claude Code - Frontend',
      group: 'Modellgruppe',
      groupPlaceholder: 'Modellgruppe wählen (optional)',
      member: 'Mitglied zuweisen',
      quota: 'Schlüssel-Limit (USD)',
      quotaHint: '0 = unbegrenzt (maximal bis zum Mitglieder-Limit).',
      quotaExceedsMemberCap: 'Das Schlüssel-Limit darf das Mitglieder-Limit (${limit}) nicht überschreiten.',
      keyColumn: 'API-Schlüssel',
      ownerColumn: 'Mitglied',
      spendColumn: 'Genutzt / Limit',
      statusColumn: 'Status',
      empty: 'Noch keine Team-API-Schlüssel erstellt.',
      copyKey: 'Schlüssel kopieren',
      copied: 'Kopiert',
      revoke: 'Widerrufen',
      revokeConfirm: 'Team-Schlüssel „{name}“ widerrufen? Anfragen damit schlagen sofort fehl.',
      createdSuccess: 'Team-API-Schlüssel erstellt',
      revokedSuccess: 'Team-API-Schlüssel widerrufen'
    },
    usage: {
      title: 'Nutzung & Ersparnis pro Mitglied',
      description: 'Verfolgen Sie API-Ausgaben, Tokens und Ersparnisse gegenüber offiziellen Preisen pro Mitglied.',
      member: 'Mitglied',
      requests: 'Anfragen',
      tokens: 'Tokens',
      billedCost: 'Abgerechnet',
      savedCost: 'Ersparnis vs. offiziell',
      budgetUsage: 'Budgetauslastung',
      empty: 'Noch keine Team-Nutzung aufgezeichnet.',
      totalBilled: 'Gesamt abgerechnet',
      totalSaved: 'Gesamt gespart',
      totalRequests: 'Gesamtanfragen'
    },
    invitePage: {
      title: 'Team-Einladung',
      subtitle: 'Prüfen Sie die Details unten, um die Einladung anzunehmen und dem Team beizutreten.',
      invitedTo: 'Eingeladen zu Workspace',
      roleLabel: 'Zugewiesene Rolle',
      budgetLabel: 'Ihr Ausgabenlimit',
      inviterLabel: 'Eingeladen von',
      invitedEmailLabel: 'Eingeladene E-Mail',
      expiresLabel: 'Gültig bis',
      acceptButton: 'Annehmen & beitreten',
      accepting: 'Trete bei...',
      acceptSuccess: 'Willkommen bei {name}!',
      goToTeams: 'Zu Teams',
      invalidTitle: 'Einladung nicht verfügbar',
      wrongEmailHint: 'Stellen Sie sicher, dass Sie mit genau der eingeladenen E-Mail-Adresse angemeldet sind.',
      statusExpired: 'Diese Einladung ist abgelaufen.',
      statusRevoked: 'Diese Einladung wurde widerrufen.',
      statusAccepted: 'Diese Einladung wurde bereits angenommen.'
    }
  },
  admin: {
    accounts: {
      deepSeekTemperatureCompat: 'DeepSeek-Temperature-Kompatibilität (Bailian-Proxy)',
      deepSeekTemperatureCompatHint: 'Nur für Proxys aktivieren, die an Bailian weiterleiten. Bei DeepSeek-Anfragen werden Werte unter 0 auf 0 und Werte ab 2 auf 1,99 gesetzt. Deaktiviert lassen, um temperature unverändert weiterzuleiten.'
    },
    groups: {
      translationSettings: {
        title: 'Übersetzungs-Engine-Einstellungen',
        description: 'Wählen Sie den Übersetzungsanbieter (Bilibili Index-Translate oder OpenAI-kompatible API), der gemeinsam für Gruppen, Blog und Dokumentation genutzt wird.'
      },
      batchTranslate: {
        button: 'Stapelübersetzung',
        title: 'Gruppen im Stapel automatisch übersetzen',
        description: 'Ergänzt automatisch fehlende Übersetzungen für Gruppennamen und -beschreibungen mit dem konfigurierten Anbieter.',
        targetLocales: 'Zielsprachen',
        selectAll: 'Alle auswählen',
        clearSelection: 'Leeren',
        overwriteLabel: 'Bestehende Übersetzungen überschreiben',
        overwriteHint: 'Standardmäßig deaktiviert, damit vorhandene Übersetzungen erhalten bleiben und nur fehlende Einträge ergänzt werden.',
        start: 'Stapelübersetzung starten',
        running: 'Übersetze...',
        progressCurrent: 'Übersetze „{name}“ ({current}/{total})...',
        summaryTitle: 'Ergebnis der Stapelübersetzung',
        summaryTotal: '{total} Gruppe(n) verarbeitet',
        statTranslated: 'Übersetzt',
        statSkipped: 'Übersprungen',
        statFailed: 'Fehlgeschlagen',
        errorsTitle: 'Fehlgeschlagene Gruppen',
        completedSuccess: 'Stapelübersetzung abgeschlossen: {translated} übersetzt, {skipped} übersprungen.',
        completedWithErrors: 'Stapelübersetzung mit Fehlern abgeschlossen: {translated} übersetzt, {skipped} übersprungen, {failed} fehlgeschlagen.',
        failed: 'Stapelübersetzung fehlgeschlagen. Prüfen Sie die Anbietereinstellungen und versuchen Sie es erneut.'
      },
      limitHours: '{hours} Std.',
      subscription: {
        windowHours: 'Rollierendes Burst-Fenster (Stunden)',
        windowHoursHint: 'Auf 0 setzen zum Deaktivieren. Beispiel: 5 Std. begrenzt den rollierenden 5-Stunden-Spitzenverbrauch (0–168 Stunden).',
        windowOff: 'Aus',
        windowHoursOption: '{hours} Std.',
        windowHoursInvalid: 'Die Fensterstunden müssen eine ganze Zahl zwischen 0 und 168 sein',
        windowLimit: 'Limit für rollierendes Fenster (USD)',
        windowLimitHint: 'Maximal zulässiger Verbrauch pro rollierendem {hours}-Stunden-Fenster. Leer lassen für kein Limit.',
        allowBalanceOverflow: 'Zusatznutzung erlauben (Guthaben-Überlauf)',
        allowBalanceOverflowHint: 'Wenn ein Abo-Kontingent erreicht ist, werden Anfragen für Nutzer mit aktivierter Zusatznutzung automatisch über das Prepaid-Guthaben abgerechnet statt HTTP 429 zurückzugeben.',
        extraUsageBadge: 'Zusatznutzung'
      },
      explicitPricing: {
        deepseekToolsTitle: 'DeepSeek-Tool-Preise',
        deepseekToolsHint: 'Gilt für Search-, Fetch-, OCR-, TTS- und ASR-Endpunkte. Leer lassen für offizielle Basispreise; 0 bedeutet kostenlos. Ein leeres Fetch-Feld übernimmt den Search-Basispreis. Standardmäßig gilt der effektive Gruppen-/Nutzerfaktor (ohne Spitzenzeit), oder aktivieren Sie einen unabhängigen Tool-Faktor.',
        deepseekToolsEnableHint: "Wählen Sie aus, welche eigenständigen DeepSeek-Tool-Endpunkte für diese Gruppe aktiviert sind. Deaktivierte Tools werden im Modellkatalog ausgeblendet und unter /v1/tools/* blockiert.",
        deepseekToolsSelectAll: "Alle auswählen",
        deepseekToolsDisableAll: "Alle deaktivieren",
        deepseekToolsAllDisabledNotice: "Alle eigenständigen DeepSeek-Tools sind für diese Gruppe deaktiviert. Sie werden im Modellkatalog nicht angezeigt und /v1/tools/*-Anfragen liefern 403.",
        deepseekToolPreviewDisabled: "Deaktiviert",
        toolRateIndependent: 'Unabhängigen Tool-Faktor verwenden',
        toolRateMultiplier: 'Unabhängiger Tool-Faktor',
        deepseekSearchPricePer1k: 'Search-Basispreis pro 1.000 Aufrufe',
        deepseekSearchPricePlaceholder: 'Standard 5',
        deepseekFetchPricePer1k: 'Fetch-Basispreis pro 1.000 Aufrufe',
        deepseekFetchPricePlaceholder: 'Standardmäßig wie Search (oder 5)',
        ocrPricePer1kPages: 'OCR-Basispreis pro 1.000 Seiten',
        ocrPricePlaceholder: 'Standard 1,5',
        deepseekTtsPerMillionChars: 'TTS-Basispreis pro 1 Mio. Zeichen',
        deepseekTtsPlaceholder: 'Standard 300 (3 pro 10.000 Zeichen)',
        deepseekAsrPerHour: 'ASR-Basispreis pro Stunde',
        deepseekAsrPlaceholder: 'Standard 0,78',
        deepseekToolPreviewTitle: 'Vorschau effektiver Stückpreise ({multiplier}x)',
        deepseekToolPreviewFree: 'Kostenlos',
        deepseekToolPreviewInherited: 'Übernimmt Search',
        deepseekToolPreviewDefault: 'Standard',
        invalidDeepseekToolPrice: 'DeepSeek-Tool-Preise und der unabhängige Tool-Faktor müssen nicht-negative Zahlen sein. Leer lassen für Standardpreise.',
        searchProviderBaseUrl: 'Dedizierte Search/Fetch-Basis-URL',
        searchProviderBaseUrlPlaceholder: 'Leer verwendet die Basis-URL des Modellkontos',
        searchProviderApiKey: 'Dedizierter Search/Fetch-API-Key',
        searchProviderApiKeyPlaceholder: 'Leer lässt den Key unverändert; wird nie zurückgesendet',
        searchProviderApiKeyConfigured: 'Ein Key ist konfiguriert. Leer lassen, um ihn beizubehalten.',
        searchProviderApiKeyClear: 'Gespeicherten Search-Key löschen'
      }
    },
    subscriptions: {
      window: 'Rollierendes Fenster',
      windowHoursLabel: '{hours}h',
      resetQuotaSelectWindows: "Wählen Sie die Kontingentfenster zum Zurücksetzen für '{user}':",
      resetRollingWindow: 'Rollierendes Fenster zurücksetzen',
      resetRollingWindowHours: 'Rollierendes Fenster zurücksetzen ({hours} Std.)',
      resetQuotaSelectAtLeastOne: 'Wählen Sie mindestens ein Kontingentfenster zum Zurücksetzen aus',
      resetQuotaHint: 'Der Verbrauch in den ausgewählten Fenstern wird auf Null gesetzt und die Timer werden neu gestartet.',
      extraUsageOn: 'Zusatznutzung: EIN',
      extraUsageOff: 'Zusatznutzung: AUS',
      autoRenewWaffo: 'Auto-Verlängerung: Waffo',
      autoRenewWaffoPastDue: 'Waffo: Überfällig',
      autoRenewWaffoCanceling: 'Waffo: Kündigung geplant',
      autoRenewWaffoCanceled: 'Waffo: Gekündigt',
      autoRenewWallet: 'Auto-Verlängerung: Guthaben/Karte',
      autoRenewFailed: 'Verlängerung fehlgeschlagen ({count})'
    },
    channels: {
      form: {
        defaultPrices: 'Standardpreise (Fallback, wenn kein Intervall zutrifft)'
      }
    },
    settings: {
      emailProvider: {
        label: 'E-Mail-Anbieter',
        smtp: 'SMTP',
        resend: 'Resend (HTTP API)',
        smtpHint: 'E-Mails über einen Standard-SMTP-Server versenden.',
        resendHint: 'E-Mails über die Resend-HTTP-API versenden, ohne SMTP-Ports zu öffnen.'
      },
      resend: {
        title: 'Resend-Einstellungen',
        description: 'Resend-HTTP-API für den zuverlässigen Versand von Transaktions-E-Mails konfigurieren',
        apiKey: 'Resend-API-Schlüssel',
        apiKeyPlaceholder: 're_xxxxxxxxx',
        apiKeyConfiguredPlaceholder: 'Konfiguriert (zum Beibehalten leer lassen)',
        apiKeyHint: 'Erstellen Sie einen API-Schlüssel in Ihrem Resend-Dashboard:',
        apiKeyConfiguredHint: 'API-Schlüssel konfiguriert. Leer lassen, um den aktuellen Wert beizubehalten, oder verwalten unter',
        apiKeysLink: 'Resend API Keys',
        fromEmail: 'Absender-E-Mail',
        fromEmailPlaceholder: "noreply{'@'}mail.yourdomain.com",
        fromEmailHint: "Verwenden Sie eine verifizierte Domain-Adresse (z. B. noreply{'@'}mail.yourdomain.com) oder onboarding{'@'}resend.dev für Sandbox-Tests.",
        fromName: 'Absendername',
        fromNamePlaceholder: 'Sub2API',
        fromNameHint: 'Optionaler Anzeigename für Empfänger.',
        replyTo: 'Antwortadresse (Reply-To)',
        replyToPlaceholder: "support{'@'}yourdomain.com",
        replyToHint: 'Optionale Adresse für Antworten auf System-E-Mails.',
        connectionSuccess: 'Resend-API-Verbindung erfolgreich geprüft',
        failedToTest: 'Prüfung der Resend-API-Verbindung fehlgeschlagen',
        broadcastSectionTitle: 'Broadcasts & Subdomain-Isolation (Optional)',
        broadcastSectionDescription: "Verwenden Sie eine eigene Subdomain (z. B. news{'@'}news.yourdomain.com) für Kunden-Broadcasts, damit Abmeldungen oder Bounces niemals transaktionale Verifizierungs- oder Passwort-Reset-E-Mails beeinträchtigen. Leer lassen, um die Absender-E-Mail oben wiederzuverwenden.",
        openBroadcastsLink: 'Kunden-Broadcasts öffnen',
        broadcastFromEmail: 'Broadcast-Absender-E-Mail',
        broadcastFromEmailPlaceholder: "news{'@'}news.yourdomain.com",
        broadcastFromEmailHint: "Optionale dedizierte Absenderadresse (z. B. news{'@'}news.yourdomain.com). Verwendet sonst die Absender-E-Mail oben.",
        broadcastFromName: 'Broadcast-Absendername',
        broadcastFromNamePlaceholder: 'Sub2API Updates',
        broadcastFromNameHint: 'Optionaler Anzeigename für Broadcasts. Fällt sonst auf Absendername oder Website-Namen zurück.',
        broadcastReplyTo: 'Broadcast-Antwortadresse (Reply-To)',
        broadcastReplyToPlaceholder: "hello{'@'}yourdomain.com",
        broadcastReplyToHint: 'Optionale Antwortadresse für Broadcasts. Fällt sonst auf die Antwortadresse oben zurück.'
      },
      testEmail: {
        descriptionResend: 'Eine Test-E-Mail über Resend senden, um API-Schlüssel und Absendereinstellungen zu prüfen'
      },
      payment: {
        providerWaffo: 'Waffo Pancake (MoR)',
        field_taxCategory: 'Steuerkategorie',
        field_environment: 'Umgebung',
        field_allowPromotionCodes: 'Gutscheincodes erlauben',
        field_webhookPublicKey: 'Webhook-Public-Key',
        field_waffoMerchantIdHint: 'Merchant ID aus dem Waffo-Dashboard (z. B. MER_xxx).',
        field_waffoStoreIdHint: 'Store ID aus dem Waffo-Dashboard (z. B. STO_xxx).',
        field_waffoPrivateKeyHint: 'Privater RSA-Händlerschlüssel (PEM oder Base64 PKCS#8/PKCS#1) zum Signieren von Waffo-API-Anfragen. Beim Bearbeiten leer lassen, um den gespeicherten Schlüssel beizubehalten.',
        field_waffoProductIdHint: 'Optionale Waffo Product ID (z. B. PROD_xxx). Leer lassen, damit das Backend automatisch ein Standardprodukt mit dynamischem Preis erstellt oder wiederverwendet.',
        field_waffoTaxCategoryHint: 'Steuerkategorie für die globale MoR-Steuerberechnung von Waffo (Standard: saas).',
        field_waffoEnvironmentHint: 'Wählen Sie auto, um der Waffo-API-Basis-URL zu folgen, oder erzwingen Sie den Modus prod / test.',
        field_waffoAllowPromotionCodesHint: 'Legt fest, ob Nutzer auf der gehosteten Checkout-Seite Waffo-Gutscheincodes eingeben können (Standard: false).',
        field_waffoWebhookPublicKeyHint: 'Optionaler öffentlicher RSA-Schlüssel von Waffo (PEM oder Base64) zur Prüfung von Webhook-Signaturen. Leer lassen, um den integrierten Schlüssel der aktiven Umgebung zu verwenden.',
        field_waffoApiBaseHint: 'Waffo-Pancake-API-Basis-URL. Standard: https://api.waffo.ai.',
        waffoWebhookHint: 'Konfigurieren Sie die folgende URL als Webhook-Endpunkt im Waffo-Dashboard, damit abgeschlossene Zahlungen automatisch gutgeschrieben werden:',
        waffoGuideSummary: 'Akzeptieren Sie globale Zahlungen über den gehosteten Waffo-Pancake-Checkout mit Merchant-of-Record-(MoR)-Steuerabwicklung.',
        waffoGuideStep1: 'Geben Sie Ihre Merchant ID, Store ID und den privaten RSA-Schlüssel aus dem Waffo-Dashboard ein.',
        waffoGuideStep2: 'Hinterlegen Sie die untenstehende Webhook-URL im Waffo-Dashboard (und fügen Sie optional einen eigenen Webhook-Public-Key ein).',
        waffoGuideStep3: 'Wählen Sie Popup- oder Weiterleitungsmodus für den gehosteten Checkout; Bestellungen werden nach Eingang des verifizierten Webhooks gutgeschrieben.',
        waffoGuideNote: 'Waffo Pancake fungiert als Merchant of Record (MoR). Automatische API-Rückerstattungen sind hier deaktiviert; bitte führen Sie Rückerstattungen direkt im Waffo-Dashboard durch.',
        waffoRefundDisabledNote: 'Waffo-Pancake-MoR-Rückerstattungen müssen im Waffo-Dashboard durchgeführt werden; automatische Rückerstattungsschalter sind deaktiviert.',
      }
    },
    emailBroadcasts: {
      title: 'E-Mail-Broadcasts',
      description: 'Kundensegmente synchronisieren und Modell-Launches, Produkt-Updates sowie Ankündigungen über Resend Broadcasts versenden.',
      actions: {
        emailSettings: 'E-Mail-Einstellungen',
        openResendDashboard: 'Resend-Dashboard öffnen',
        refresh: 'Aktualisieren',
        newBroadcast: 'Neuer Broadcast',
      },
      status: {
        fromLabel: 'Broadcast-Absender',
        replyToLabel: 'Antwortadresse',
        notConfigured: 'Nicht konfiguriert',
        dedicatedDomainBadge: 'Eigene Broadcast-Domain aktiv',
        subdomainTipBadge: 'Subdomain-Tipp',
        subdomainTipHint: "Es wird derselbe Absender wie für Transaktions-E-Mails verwendet. Konfigurieren Sie eine eigene Subdomain (z. B. news{'@'}news.yourdomain.com) in den E-Mail-Einstellungen.",
        unsubscribedBadge: '{count} abgemeldet',
      },
      alerts: {
        notConfiguredTitle: 'Resend-API-Schlüssel nicht konfiguriert',
        notConfiguredDesc: 'Konfigurieren Sie Ihren Resend-API-Schlüssel und eine verifizierte Absenderdomain in den E-Mail-Einstellungen, bevor Sie Kontakte synchronisieren oder Broadcasts senden.',
        goToSettings: 'Zu den E-Mail-Einstellungen',
        fullAccessTitle: 'Resend Full-Access-API-Schlüssel erforderlich',
        fullAccessDesc: 'Resend Broadcasts, Segmente und Kontakte erfordern einen Full-Access-API-Schlüssel (Nur-Senden-Schlüssel reichen nicht aus). Erstellen Sie einen Full-Access-Schlüssel in Resend und aktualisieren Sie ihn in den Einstellungen.',
        openResendApiKeys: 'Resend API Keys öffnen',
      },
      tabs: {
        broadcasts: 'Broadcasts',
        directBatch: 'Direkter Batch-Versand',
        segmentsSync: 'Segmente & Kundensync',
      },
      table: {
        name: 'Kampagne',
        subject: 'Betreff',
        segment: 'Segment',
        status: 'Status',
        time: 'Geplant / Gesendet',
        actions: 'Aktionen',
        untitled: 'Unbenannter Broadcast',
        sentAt: 'Gesendet',
        scheduledAt: 'Geplant',
        createdAt: 'Erstellt',
        emptyTitle: 'Noch keine E-Mail-Broadcasts',
        emptyDesc: 'Synchronisieren Sie ein Kundensegment und erstellen Sie Ihre erste Broadcast-Kampagne.',
        viewDetail: 'Ansehen',
        sendNow: 'Jetzt senden',
        schedule: 'Planen',
        delete: 'Löschen',
      },
      broadcastStatuses: {
        draft: 'Entwurf',
        queued: 'Warteschlange',
        sending: 'Wird gesendet',
        sent: 'Gesendet',
        scheduled: 'Geplant',
        cancelled: 'Abgebrochen',
      },
      composer: {
        title: 'Neuer E-Mail-Broadcast',
        starterTemplates: 'Schnellvorlagen',
        templates: {
          model_launch: 'Neuer Modell-Launch',
          product_update: 'Produkt-Update',
          promo_offer: 'Sonderaktion / Aufladebonus',
        },
        nameLabel: 'Kampagnenname',
        namePlaceholder: 'z. B. Q2 Modell-Launch',
        segmentLabel: 'Zielsegment',
        segmentPlaceholder: 'Resend-Segment auswählen',
        noSegmentsHint: 'Noch keine Segmente vorhanden.',
        manageSegmentsLink: 'Segment erstellen oder synchronisieren',
        subjectLabel: 'Betreff',
        subjectPlaceholder: 'E-Mail-Betreff eingeben',
        previewTextLabel: 'Vorschautext',
        previewTextPlaceholder: 'Kurze Vorschau im Posteingang (optional)',
        senderOverridesToggle: 'Absender überschreiben (Optional)',
        fromEmailLabel: 'Absender-E-Mail (Override)',
        fromNameLabel: 'Absendername (Override)',
        replyToLabel: 'Reply-To (Override)',
        htmlContentLabel: 'HTML-Inhalt',
        htmlPlaceholder: 'Responsiven HTML-E-Mail-Inhalt einfügen oder schreiben...',
        viewSplit: 'Geteilt',
        viewHtml: 'HTML',
        viewPreview: 'Vorschau',
        mergeTagsLabel: 'Platzhalter einfügen',
        mergeTagFirstNameTitle: 'Vorname des Empfängers mit Fallback einfügen',
        mergeTagUnsubscribeTitle: 'Resend-Ein-Klick-Abmeldelink einfügen',
        previewHeading: 'Sandbox-Live-Vorschau',
        complianceNote: 'List-Unsubscribe-Header und ein Ein-Klick-Abmeldelink im Footer werden bei jedem Broadcast automatisch sichergestellt.',
        testPreviewLabel: 'Testvorschau senden',
        testPreviewPlaceholder: "admin{'@'}yourdomain.com",
        sendTestPreview: 'Test senden',
        sendingTest: 'Test wird gesendet...',
        scheduleAtLabel: 'Geplante Versandzeit',
        saveDraft: 'Als Entwurf speichern',
        scheduleSend: 'Planen',
        sendNow: 'Jetzt senden',
        saving: 'Speichern...',
        sending: 'Senden...',
        validationRequired: 'Bitte wählen Sie ein Zielsegment aus und füllen Sie Betreff sowie HTML-Inhalt aus.',
        validationTestEmail: 'Bitte geben Sie eine gültige Empfängeradresse für die Testvorschau ein.',
        validationScheduleTime: 'Bitte wählen Sie ein gültiges Datum und eine gültige Uhrzeit.',
      },
      detail: {
        title: 'Broadcast-Details',
        from: 'Absender',
        replyTo: 'Antwortadresse',
        segment: 'Segment',
        status: 'Status',
        subject: 'Betreff',
        previewText: 'Vorschautext',
        createdAt: 'Erstellt am',
        scheduledAt: 'Geplant für',
        sentAt: 'Gesendet am',
        htmlPreview: 'Sandbox-HTML-Vorschau',
      },
      confirmSend: {
        title: 'Broadcast-Versand bestätigen',
        message: 'Dieser Broadcast wird sofort für alle abonnierten Kontakte im ausgewählten Segment in die Versandwarteschlange gestellt.',
        segmentLabel: 'Zielsegment',
        subjectLabel: 'Betreff',
        confirmButton: 'Bestätigen & jetzt senden',
      },
      scheduleDialog: {
        title: 'Broadcast planen',
        message: 'Wählen Sie Datum und Uhrzeit für den Versand dieses Entwurfs über Resend.',
        datetimeLabel: 'Versandzeit',
        confirmButton: 'Broadcast planen',
      },
      confirmDeleteBroadcast: {
        title: 'Broadcast löschen',
        message: 'Möchten Sie den Broadcast „{name}“ wirklich löschen? Diese Aktion kann nicht rückgängig gemacht werden.',
      },
      segments: {
        title: 'Resend-Segmente',
        description: 'Verwalten Sie Zielgruppensegmente in Ihrem Resend-Konto.',
        createPlaceholder: 'Neuer Segmentname (z. B. Aktive Entwickler)',
        createButton: 'Segment erstellen',
        emptyTitle: 'Noch keine Segmente',
        emptyDesc: 'Erstellen Sie hier ein Segment oder legen Sie beim Synchronisieren direkt ein neues an.',
        copyId: 'ID kopieren',
        copiedId: 'Kopiert',
        createdAt: 'Erstellt',
        delete: 'Segment löschen',
        confirmDeleteTitle: 'Segment löschen',
        confirmDeleteMessage: 'Segment „{name}“ aus Resend löschen? Kontakte bleiben erhalten, werden aber von diesem Segment getrennt.',
      },
      sync: {
        title: 'Sub2API-Kunden in Segment synchronisieren',
        description: 'Filtern Sie aktive Sub2API-Benutzer und synchronisieren Sie sie für Broadcasts in ein Resend-Segment.',
        targetSegmentLabel: 'Zielsegment',
        modeExisting: 'Vorhandenes Segment',
        modeCreateNew: 'Neues Segment erstellen',
        newSegmentNamePlaceholder: 'z. B. Zahlende Kunden',
        audienceFilterLabel: 'Zielgruppenfilter',
        filters: {
          all_active: 'Alle aktiven Benutzer',
          positive_balance: 'Zahlend / Positives Guthaben',
          group: 'Bestimmte Gruppe',
          recent_active: 'Kürzlich aktiv',
        },
        groupLabel: 'Zielgruppe',
        groupPlaceholder: 'Gruppe auswählen',
        daysLabel: 'Aktiv innerhalb der letzten',
        daysUnit: 'Tage',
        limitLabel: 'Kontaktlimit',
        limitHint: 'Sicherheitslimit pro Durchlauf (1 bis 5.000).',
        previewButton: 'Treffer anzeigen',
        previewing: 'Wird geladen...',
        syncButton: 'Mit Resend synchronisieren',
        syncing: 'Wird synchronisiert...',
        unsubscribeNote: 'Bereits in Resend abgemeldete Kontakte werden strikt geschützt und niemals erneut angemeldet.',
        previewMatchedCount: '{count} passende Benutzer gefunden',
        previewSampleLabel: 'Beispiel-E-Mail-Adressen:',
        freeTierWarning: 'Überschreitet das Resend-Free-Limit ({limit} Kontakte)',
        resultTitle: 'Synchronisierungsbericht — {segment}',
        metrics: {
          totalMatched: 'Treffer gesamt',
          created: 'Neu erstellt',
          linkedExisting: 'Verknüpft',
          preservedUnsubscribed: 'Abmeldungen geschützt',
          skippedInvalid: 'Ungültig übersprungen',
          failed: 'Fehlgeschlagen',
        },
        errorsTitle: 'Teilweise Synchronisierungsfehler (bereinigt):',
        validationTarget: 'Bitte wählen Sie ein vorhandenes Segment oder geben Sie einen neuen Segmentnamen ein.',
        validationGroup: 'Bitte wählen Sie eine Gruppe für den Gruppenfilter aus.',
        statusRunning: 'Synchronisierung im Hintergrund',
        statusCompleted: 'Abgeschlossen',
        statusFailed: 'Fehlgeschlagen',
        statusCancelled: 'Abgebrochen',
        progressLabel: '{processed} / {total} verarbeitet',
        cancelButton: 'Synchronisierung abbrechen',
        cancelling: 'Wird abgebrochen...',
        backgroundHint: 'Die Synchronisierung läuft asynchron im Hintergrund. Sie können die Seite gefahrlos neu laden oder verlassen und später zurückkehren.',
      },
      directBatch: {
        bannerTitle: 'Keine Resend-Kontakte benötigt — Resend Batch API',
        bannerDesc: 'Sendet E-Mails in 100er-Batches direkt an gefilterte Sub2API-Nutzer über Ihr Versandkontingent und umgeht das 1.000-Kontakte-Limit. Jede E-Mail enthält signierte RFC-8058-Ein-Klick-Abmeldelinks und -Header.',
        audienceTitle: '1. Zielgruppe',
        audienceDesc: 'Filtert aktive Sub2API-Nutzer direkt aus der Datenbank. Abgemeldete Adressen werden automatisch ausgeschlossen.',
        limitLabel: 'Maximales Versandlimit',
        limitHint: 'Sicherheitslimit pro Lauf (1 bis 50.000 Empfänger).',
        previewButton: 'Empfänger anzeigen',
        previewing: 'Berechne...',
        previewSummary: '{eligible} berechtigte Empfänger · {batches} Batches ({batchSize}/Batch)',
        previewSkippedUnsub: '{count} abgemeldete übersprungen',
        previewSkippedInvalid: '{count} ungültige übersprungen',
        composerTitle: '2. E-Mail verfassen & direkt senden',
        composerDesc: 'Unterstützt Vorname und Ein-Klick-Abmeldelink-Platzhalter. Senden Sie zuerst eine Test-E-Mail vor dem Start.',
        launchButton: 'Direkten Batch-Versand starten',
        launching: 'Startet...',
        validationRequired: 'Bitte Betreff und HTML-Inhalt ausfüllen.',
        confirmTitle: 'Direkten Batch-Versand bestätigen',
        confirmMessage: 'Startet einen Hintergrundjob über die Resend Batch API (0 Kontakte verbraucht).',
        confirmAudienceLabel: 'Zielgruppenfilter',
        confirmEstimatedLabel: 'Geschätzte Empfänger',
        confirmSubjectLabel: 'Betreff',
        confirmButton: 'Bestätigen & senden',
        progressTitle: 'Aktueller Batch-Fortschritt',
        progressBatches: 'Batches {completed} / {total}',
        backgroundHint: 'Der Batch-Versand läuft asynchron auf dem Server. Sie können diese Seite gefahrlos schließen.',
        cancelButton: 'Versand abbrechen',
        cancelling: 'Wird abgebrochen...',
        metrics: {
          totalMatched: 'Ziel-Empfänger',
          sent: 'Gesendet',
          failed: 'Fehlgeschlagen',
          skippedUnsubscribed: 'Abgemeldete übersprungen',
          skippedInvalid: 'Ungültige übersprungen',
          batches: 'Batches',
        },
        historyTitle: 'Letzte Batch-Läufe',
        historyEmpty: 'In dieser Server-Sitzung wurden noch keine Batch-Läufe aufgezeichnet.',
        historyColumns: {
          campaign: 'Kampagne / Betreff',
          audience: 'Zielgruppe',
          progress: 'Zugestellt',
          status: 'Status',
          startedAt: 'Gestartet',
        },
        statusRunning: 'Sendet im Hintergrund',
        statusCompleted: 'Abgeschlossen',
        statusFailed: 'Fehlgeschlagen',
        statusCancelled: 'Abgebrochen',
        errorsTitle: 'Batch-Fehler (bereinigt):',
      },
      toasts: {
        loadFailed: 'Kommunikation mit der Resend-Broadcasts-API fehlgeschlagen',
        broadcastCreatedDraft: 'Broadcast als Entwurf gespeichert',
        broadcastSent: 'Broadcast in die Versandwarteschlange eingereiht',
        broadcastScheduled: 'Broadcast erfolgreich geplant',
        broadcastDeleted: 'Broadcast gelöscht',
        testSent: 'Testvorschau an {email} gesendet (ID: {id})',
        segmentCreated: 'Segment „{name}“ erstellt',
        segmentDeleted: 'Segment gelöscht',
        syncCompleted: 'Kundensynchronisierung abgeschlossen ({created} erstellt, {linked} verknüpft)',
        syncStarted: 'Hintergrund-Kontaktsynchronisierung gestartet ({total} Treffer)',
        syncCancelled: 'Kontaktsynchronisierung abgebrochen',
        directBatchStarted: 'Direkter Batch-Versand gestartet ({total} Empfänger in {batches} Batches)',
        directBatchCompleted: 'Batch-Versand abgeschlossen ({sent} gesendet, {failed} fehlgeschlagen)',
        directBatchCancelled: 'Batch-Versand abgebrochen',
        directBatchEmpty: 'Keine berechtigten Empfänger für diesen Filter',
      },
    }
  },
  keys: {
    title: 'API-Schlüssel'
  },
  planOps: {
    tags: {
      recommended: 'Empfohlen',
      popular: 'Beliebt',
      new: 'Neu'
    }
  },
  availableChannels: {
    pricing: {
      videoPrice: 'Videopreis',
      unitPerSecond: '/ Sekunde'
    }
  },
  payment: {
    methods: {
      bepusdt_local: 'USDT On-Chain',
      waffo: 'Waffo Pancake'
    },
    qr: {
      cryptoTitle: 'USDT / USDC-Zahlung',
      cryptoHint: 'Mit Ihrer Krypto-Wallet scannen oder die Zahlungsseite öffnen',
      renderFailed: 'QR-Code konnte nicht erzeugt werden.',
      openHere: 'Zahlungsseite öffnen'
    },
    errors: {
      USDT_NETWORK_REQUIRED: 'Wählen Sie ein USDT-Netzwerk aus, bevor Sie die Bestellung erstellen.',
      USDT_UNAVAILABLE: 'Der integrierte USDT-Checkout ist für dieses Netzwerk derzeit nicht verfügbar.'
    },
    planCard: {
      windowLimit: 'Burst-Fenster',
      extraUsageSupported: 'Zusatznutzung unterstützt',
      waffoAutoRenew: 'Waffo Auto-Verlängerung'
    },
    admin: {
      windowLimit: 'Burst-Fenster',
      extraUsage: 'Zusatznutzung',
      extraUsageSupported: 'Unterstützt',
      extraUsageDisabled: 'Deaktiviert',
      waffoProductId: 'Waffo Abo-Produkt-ID (Optional)',
      waffoProductIdPlaceholder: 'PRD_... (leer lassen für Einmalzahlung)',
      waffoProductIdHint: 'Wenn gesetzt, nutzt der Waffo-Checkout dieses wiederkehrende Waffo-Pancake-Abo-Produkt für automatische Verlängerungen.'
    }
  },
  subscriptionProgress: {
    windowShort: '{hours}h'
  },
  userSubscriptions: {
    rollingWindow: 'Rollierendes Fenster ({hours} Std.)',
    extraUsageTitle: 'Zusatznutzung (Nutzungsbasierter Überlauf)',
    extraUsageDesc: 'Wenn ein Abo-Kontingent erreicht ist, werden Anfragen automatisch über Ihr Prepaid-Guthaben abgerechnet statt HTTP 429 zurückzugeben.',
    extraUsageOn: 'Aktiviert',
    extraUsageOff: 'Aus',
    extraUsageEnabled: 'Zusatznutzung aktiviert — Anfragen über dem Kontingent werden über Ihr Guthaben abgerechnet',
    extraUsageDisabled: 'Zusatznutzung deaktiviert',
    extraUsageUpdateFailed: 'Einstellung für Zusatznutzung konnte nicht aktualisiert werden',
    autoRenewTitle: 'Automatische Verlängerung',
    autoRenewOn: 'Aktiviert',
    autoRenewOff: 'Aus',
    autoRenewWalletDesc: 'Verlängert automatisch vor Ablauf zuerst über Ihr Guthaben oder bei unzureichendem Guthaben über Ihre hinterlegte Karte.',
    autoRenewWaffoActive: 'Waffo Auto-Verlängerung',
    autoRenewWaffoPastDue: 'Zahlung überfällig',
    autoRenewWaffoCanceling: 'Endet zum Laufzeitende',
    autoRenewWaffoDesc: 'Dieses Abo wird automatisch über Waffo abgerechnet. Verwalten Sie Zahlungsmethode oder Kündigung im Waffo-Kundenportal.',
    manageInWaffoPortal: 'Im Waffo-Portal verwalten',
    autoRenewPlanLabel: 'Verlängerungsplan',
    autoRenewEnabled: 'Automatische Verlängerung aktiviert',
    autoRenewDisabled: 'Automatische Verlängerung deaktiviert',
    autoRenewUpdateFailed: 'Einstellung für automatische Verlängerung konnte nicht aktualisiert werden',
    waffoPortalOpenFailed: 'Waffo-Abrechnungsportal konnte nicht geöffnet werden',
    autoRenewLastError: 'Letzter Fehler bei der Verlängerung: {error}'
  },
  usdt: {
    network: 'Netzwerk',
    scan: 'Mit Ihrer Wallet scannen oder diese Adresse kopieren',
    copy: 'Adresse kopieren',
    status: {
      disabled: 'Deaktiviert',
      healthy: 'Aktiv',
      error: 'Fehler'
    },
    admin: {
      confirm: 'Erfordert {count} Blockbestätigungen',
      block: 'Geprüfter Block',
      saved: 'USDT-Einstellungen gespeichert',
      error: 'USDT-Einstellungen konnten nicht geladen oder gespeichert werden'
    },
    local: {
      title: 'Integrierter BEpusdt-Checkout',
      intro: 'Empfangen Sie USDT für Aufladungen und Abonnements an einer festen Adresse. Kein separater Cashier, kein privater Schlüssel und keine Seed-Phrase erforderlich.',
      key: 'Konfigurieren Sie denselben dauerhaften TOTP_ENCRYPTION_KEY auf allen Knoten, um Endpunkt-Zugangsdaten zu verschlüsseln.',
      watching: 'Prüfe {count} Bestellungen',
      enable: 'Neue Bestellungen annehmen',
      contract: 'Token-Vertrag',
      solid: 'Nur erfolgreiche Transfers in finalisierten (Solidified) Blöcken werden akzeptiert',
      receive: 'Dedizierte Empfangsadresse',
      keep: 'Verschlüsselter Endpunkt gespeichert. Zum Beibehalten leer lassen.',
      tronKey: 'Optional. Beim Ändern des Endpunkts erneut eingeben.',
      hint: 'Speichern Sie jeweils ein Netzwerk. Beim Deaktivieren werden laufende Zahlungen weiter geprüft. Ändern Sie die Adresse erst nach Abschluss aller Prüfungen. Verwenden Sie eine Mainnet-API mit Event-Abfragen.',
      securityWarning: 'Nur-Lese-Überwachung: Geben Sie ausschließlich eine öffentliche Empfangsadresse ein. Fügen Sie niemals private Schlüssel, Seed-Phrasen oder Mnemonics ein und verwenden Sie diese Adresse nicht in anderen Checkout- oder Auto-Sweep-Systemen.',
      approve: 'Ich habe die Mainnet-Adresse geprüft, vertraue diesem Knoten und nutze diese Adresse ausschließlich für diesen Checkout, ohne automatisches Sweeping.',
      save: 'Netzwerkeinstellungen speichern',
      before: '1 USDT entspricht 1 $. Zur eindeutigen Zuordnung wird ein Bruchteil unter 0,01 USDT hinzugefügt und nicht gutgeschrieben. Verwenden Sie eine Wallet mit Unterstützung für sechs Dezimalstellen.',
      exact: 'Exakter Empfangsbetrag inklusive Zuordnungsbruchteil',
      copyAmount: 'Exakten Betrag kopieren',
      instruction: 'Senden Sie USDT ausschließlich über {network}. Der QR-Code enthält nur die Adresse. Senden Sie den exakten Betrag in einer einzigen Transaktion und tragen Sie die Gebühren separat. Teilzahlungen oder abweichende Beträge werden nicht automatisch gutgeschrieben.',
      confirmed: 'Transfer bestätigt. Ihre Bestellung wird verarbeitet. Bitte nicht erneut senden.',
      review: 'Bestellverarbeitung fehlgeschlagen. Kontaktieren Sie den Support mit Bestellnummer und Transaktions-Hash. Bitte nicht erneut senden.',
      waiting: 'Warte auf Bestätigung. Nach dem Senden nicht stornieren oder erneut zahlen. Die Prüfung läuft auch nach Verlassen der Seite weiter.',
      expired: 'Bitte jetzt nicht mehr überweisen. Vor Ablauf geminte Zahlungen werden weiterhin geprüft. Das Ergebnis finden Sie unter Meine Bestellungen.',
      resume: 'QR-Code anzeigen',
      unavailable: 'Diese Bestellung ist beendet oder nicht verfügbar. Prüfen Sie vor einer Zahlung Meine Bestellungen.',
      errors: {
        USDT_BAD_ADDRESS: 'Prüfen Sie die Mainnet-Empfangsadresse und ihre Prüfsumme.',
        USDT_PROBE_FAILED: 'Prüfen Sie Mainnet, Knoten-Zugangsdaten und Berechtigung für Transfer-Event-Abfragen.',
        USDT_NODE_REQUIRED: 'Geben Sie den HTTPS-Endpunkt zusammen mit dem zugehörigen API-Schlüssel an.',
        USDT_NODE_INVALID: 'Verwenden Sie einen gültigen Mainnet-HTTPS-Endpunkt.',
        USDT_CONFIG_CHANGED: 'Konfiguration wurde geändert. Bitte aktualisieren und erneut versuchen.',
        USDT_IN_FLIGHT: 'Warten Sie, bis alle Prüfungen auf der alten Adresse abgeschlossen sind.',
        USDT_ADDRESS_CONFLICT: 'Wählen Sie eine separate Adresse außerhalb der Direkteinzahlungs-Wallet.',
        USDT_KEY_REQUIRED: 'Konfigurieren Sie einen dauerhaften TOTP_ENCRYPTION_KEY.',
        USDT_NETWORK_REQUIRED: 'Wählen Sie ein USDT-Netzwerk aus, bevor Sie die Bestellung erstellen.',
        USDT_UNAVAILABLE: 'Der integrierte USDT-Checkout ist für dieses Netzwerk derzeit nicht verfügbar.'
      }
    }
  },
  festival
}
