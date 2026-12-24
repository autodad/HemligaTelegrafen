-- Bättre övningsord (013): på nivå 4–6 hade många ord bara en av nivåns nya
-- bokstäver. Nu har varje ord minst två (KRUKA, TJUV, CYKEL). De gamla orden
-- stängs av men ligger kvar i tabellen. Vaktas av wordlists_test.go.

-- Nivå 4: R, K, D, U
UPDATE wordlists SET enabled = 0 WHERE language = 'sv' AND level = 4 AND text IN (
    'INSEKT', 'KANIN', 'KATT', 'KATTEN', 'LEKA', 'MASKIN', 'MASKOT', 'MATROS', 'MINUT',
    'MOROT', 'MORSE', 'MUS', 'RAMSA', 'RESA', 'SKATA', 'SKATT', 'SKATTEN', 'SKOLA',
    'SKOLAN', 'SOLROS', 'SOMMAR', 'TEATER', 'TROLL', 'TUNNEL', 'UTE');
INSERT OR IGNORE INTO wordlists (language, level, text) VALUES
    ('sv', 4, 'KRUKA'), ('sv', 4, 'KUDDAR'), ('sv', 4, 'KURIR'), ('sv', 4, 'KRUT'),
    ('sv', 4, 'KROKAR'), ('sv', 4, 'KLOKARE'), ('sv', 4, 'KLUDDA'),
    ('sv', 4, 'KLADDA'), ('sv', 4, 'KORRIDOR'), ('sv', 4, 'KRONOR'),
    ('sv', 4, 'KRITOR'), ('sv', 4, 'DRAKAR'), ('sv', 4, 'DUKA'), ('sv', 4, 'DUNKA'),
    ('sv', 4, 'DUNDER'), ('sv', 4, 'DUNDRA'), ('sv', 4, 'DUNKEL'),
    ('sv', 4, 'DOKUMENT'), ('sv', 4, 'KONDUKTOR'), ('sv', 4, 'KULTUR'),
    ('sv', 4, 'KARUSELL'), ('sv', 4, 'KALENDER'), ('sv', 4, 'KOKOSNUT'),
    ('sv', 4, 'KURRA'), ('sv', 4, 'MURARE'), ('sv', 4, 'RADERA'), ('sv', 4, 'RAKETER'),
    ('sv', 4, 'RIDDARE'), ('sv', 4, 'RODER'), ('sv', 4, 'RUNDA'), ('sv', 4, 'RUTOR'),
    ('sv', 4, 'RULLA'), ('sv', 4, 'SKRIKA'), ('sv', 4, 'SKURK'), ('sv', 4, 'SKURKAR'),
    ('sv', 4, 'SKUTTAR'), ('sv', 4, 'STRUKTUR'), ('sv', 4, 'STUDERA'),
    ('sv', 4, 'SUDOKU'), ('sv', 4, 'TURKOS'), ('sv', 4, 'UDDA'), ('sv', 4, 'UNDER'),
    ('sv', 4, 'UNDERLAND'), ('sv', 4, 'URMAKARE'), ('sv', 4, 'UTKIK'),
    ('sv', 4, 'UTRUSTA'), ('sv', 4, 'ORKIDE'), ('sv', 4, 'DRAMATIK');

-- Nivå 5: B, F, G, H, J, P, V
UPDATE wordlists SET enabled = 0 WHERE language = 'sv' AND level = 5 AND text IN (
    'AGENT', 'BADA', 'BANAN', 'BIL', 'BLOMMA', 'BOK', 'BOLL', 'BULLAR', 'BULLE',
    'BUSS', 'DETEKTIV', 'FEST', 'FISK', 'FOTO', 'GITARR', 'GLASS', 'GODIS', 'GROTTA',
    'GURKA', 'HATT', 'HIMMEL', 'HUMLA', 'HUND', 'JOKER', 'JUDO', 'JUL', 'KOMPIS',
    'PANDA', 'PIRAT', 'PUSSEL', 'ROBOT', 'SPION', 'VANTAR', 'VATTEN', 'VINTER',
    'VIOLIN', 'VULKAN');
INSERT OR IGNORE INTO wordlists (language, level, text) VALUES
    ('sv', 5, 'BEBIS'), ('sv', 5, 'BEVIS'), ('sv', 5, 'BIFF'), ('sv', 5, 'BILJETT'),
    ('sv', 5, 'BJUDA'), ('sv', 5, 'BLUFF'), ('sv', 5, 'BOLLHAV'), ('sv', 5, 'BUBBEL'),
    ('sv', 5, 'BUFFEL'), ('sv', 5, 'BUMERANG'), ('sv', 5, 'DJUP'),
    ('sv', 5, 'DJUNGEL'), ('sv', 5, 'FAVORIT'), ('sv', 5, 'FIGUR'),
    ('sv', 5, 'FLIPPER'), ('sv', 5, 'FLUGA'), ('sv', 5, 'FLUGSVAMP'),
    ('sv', 5, 'GAFFEL'), ('sv', 5, 'GALOPP'), ('sv', 5, 'GOLV'), ('sv', 5, 'GRUPP'),
    ('sv', 5, 'HAJ'), ('sv', 5, 'HAMBURGARE'), ('sv', 5, 'HAV'), ('sv', 5, 'HELG'),
    ('sv', 5, 'HIPHOP'), ('sv', 5, 'HJELM'), ('sv', 5, 'HJELP'), ('sv', 5, 'HJORT'),
    ('sv', 5, 'JAGA'), ('sv', 5, 'JAGUAR'), ('sv', 5, 'JOBBA'), ('sv', 5, 'JOGGA'),
    ('sv', 5, 'JULAFTON'), ('sv', 5, 'JULKLAPP'), ('sv', 5, 'KLUBB'),
    ('sv', 5, 'KNUFFA'), ('sv', 5, 'PAPPER'), ('sv', 5, 'PAVILJONG'),
    ('sv', 5, 'PEPPAR'), ('sv', 5, 'PIGG'), ('sv', 5, 'POJKE'), ('sv', 5, 'PROPELLER'),
    ('sv', 5, 'PUMPA'), ('sv', 5, 'SPAGETTI'), ('sv', 5, 'SPEGEL'), ('sv', 5, 'SVAMP'),
    ('sv', 5, 'TJUGO'), ('sv', 5, 'TJUV'), ('sv', 5, 'TUGGA'), ('sv', 5, 'UGGLA'),
    ('sv', 5, 'UPPGIFT'), ('sv', 5, 'VAGGA'), ('sv', 5, 'VAGN'), ('sv', 5, 'VARG'),
    ('sv', 5, 'VIPPGUNGA'), ('sv', 5, 'VOVVE');

-- Nivå 6: C, Q, W, X, Y, Z
UPDATE wordlists SET enabled = 0 WHERE language = 'sv' AND level = 6 AND text IN (
    'BACKE', 'BACON', 'BOXA', 'CHIPS', 'CHOKLAD', 'CIRKUS', 'CITRON', 'DISCO', 'DOCKA',
    'EXTRA', 'FICKLAMPA', 'FLYGA', 'FLYGPLAN', 'GYMPA', 'HYLLA', 'JACKA', 'KEX',
    'KIWI', 'KLOCKA', 'LAX', 'LEXIKON', 'LYKTA', 'MACKA', 'MIXER', 'MYGGA', 'MYRA',
    'POPCORN', 'PYJAMAS', 'PYSSEL', 'RYMDEN', 'SAX', 'SHOW', 'SOCKER', 'SQUASH',
    'TAXI', 'TEXT', 'TYGER', 'TYST', 'WEBB', 'WIFI', 'WOK', 'YOGA', 'ZEBRA', 'ZOO');
INSERT OR IGNORE INTO wordlists (language, level, text) VALUES
    ('sv', 6, 'BYXA'), ('sv', 6, 'BYXOR'), ('sv', 6, 'CAPYBARA'), ('sv', 6, 'CHECKA'),
    ('sv', 6, 'CLOWNEN'), ('sv', 6, 'COCKPIT'), ('sv', 6, 'COWBOYHATT'),
    ('sv', 6, 'CRAWL'), ('sv', 6, 'CRICKET'), ('sv', 6, 'CYKELTAXI'),
    ('sv', 6, 'CYKLIST'), ('sv', 6, 'CYKLON'), ('sv', 6, 'CYKLOP'),
    ('sv', 6, 'CYLINDER'), ('sv', 6, 'CYMBAL'), ('sv', 6, 'FILMQUIZ'),
    ('sv', 6, 'GRIZZLY'), ('sv', 6, 'HYACINT'), ('sv', 6, 'JAZZBAND'),
    ('sv', 6, 'LYCKLIG'), ('sv', 6, 'LYX'), ('sv', 6, 'LYXIG'), ('sv', 6, 'LYXPIZZA'),
    ('sv', 6, 'MEXICO'), ('sv', 6, 'MOTORCYKEL'), ('sv', 6, 'MOZZARELLA'),
    ('sv', 6, 'MUSIKQUIZ'), ('sv', 6, 'MYCKET'), ('sv', 6, 'NYCKLAR'),
    ('sv', 6, 'PIZZERIA'), ('sv', 6, 'QUIZKUNG'), ('sv', 6, 'SANDWICH'),
    ('sv', 6, 'SICKSACK'), ('sv', 6, 'SMYCKE'), ('sv', 6, 'STYCKE'),
    ('sv', 6, 'TRYCKA'), ('sv', 6, 'WALLABY'), ('sv', 6, 'WEBBQUIZ'), ('sv', 6, 'WOW'),
    ('sv', 6, 'XYLOFON'), ('sv', 6, 'YATZY'), ('sv', 6, 'YXA'), ('sv', 6, 'YXOR'),
    ('sv', 6, 'ZOOQUIZ');
