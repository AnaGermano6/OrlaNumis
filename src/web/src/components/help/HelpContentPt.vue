<template>
  <section class="card min-w-0 overflow-hidden">
    <h2 class="mb-2">Guia de iniciação ao colecionismo de moedas</h2>
    <p class="mb-6 text-body text-text-secondary">
      Tudo o que precisa de saber para começar a colecionar moedas com confiança.
    </p>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim" open>
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Primeiros passos na aplicação</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Se esta for uma conta nova, pode abrir este guia a partir do aviso do primeiro início de sessão ou, a qualquer momento, em <strong>Definições → Ajuda</strong>.</p>

        <h4>Primeiros passos recomendados</h4>
        <ol>
          <li>Crie a sua conta e abra <strong>Definições → Cópias de segurança</strong>.</li>
          <li>Transfira o <strong>Modelo CSV</strong>.</li>
          <li>Preencha as suas moedas numa folha de cálculo (Excel, Google Sheets, Numbers) e exporte como CSV.</li>
          <li>Importe o CSV em <strong>Definições → Cópias de segurança → Importar</strong>.</li>
          <li>Reveja as moedas importadas e carregue as fotografias na página de detalhe de cada moeda.</li>
        </ol>

        <h4>Colunas do CSV</h4>
        <p>Só a coluna <code>name</code> é obrigatória. Todos os outros campos são opcionais.</p>
        <table>
          <thead>
            <tr><th>Coluna</th><th>Tipo</th><th>Notas</th></tr>
          </thead>
          <tbody>
            <tr><td><code>name</code></td><td>texto</td><td>Obrigatória</td></tr>
            <tr><td><code>theme</code></td><td>texto</td><td>Um dos temas configurados pelo administrador em Admin › Propriedades das moedas (predefinidos: Sport, Fauna, Flora, People, Architecture, History, Art, Science, Navigation, Transport, Europe). Também aceite como <code>tema</code>.</td></tr>
            <tr><td><code>material</code></td><td>texto</td><td>Gold, Silver, Billon, Electrum, Copper, Bronze, Aluminium bronze, Brass, Nickel brass, Nordic gold, Copper-nickel, Nickel, Bimetallic, Aluminium, Zinc, Stainless steel, Plated steel, Other</td></tr>
            <tr><td><code>denomination</code>, <code>ruler</code>, <code>mint</code>, <code>grade</code></td><td>texto</td><td>Campos de texto livre</td></tr>
            <tr><td><code>era</code></td><td>texto</td><td>Uma das épocas configuradas pelo administrador (predefinidas: <code>ancient</code>, <code>medieval</code>, <code>modern</code>). Indique as datas reais da moeda em <code>ruler</code> ou <code>notes</code> — uma época fora da lista configurada não corresponde aos filtros de época.</td></tr>
            <tr><td><code>weightGrams</code>, <code>diameterMm</code>, <code>purchasePrice</code>, <code>currentValue</code></td><td>número</td><td>Use valores decimais. Se ficar em branco, <code>currentValue</code> assume o valor de <code>purchasePrice</code>.</td></tr>
            <tr><td><code>purchaseDate</code></td><td>data</td><td>Use <code>AAAA-MM-DD</code></td></tr>
            <tr><td><code>isWishlist</code></td><td>booleano</td><td>Use true/false</td></tr>
            <tr><td><code>purchaseLocation</code>, <code>vendorSku</code>, <code>vendorInvoice</code></td><td>texto</td><td>Registo da aquisição</td></tr>
            <tr><td><code>obverseInscription</code>, <code>reverseInscription</code>, <code>obverseDescription</code>, <code>reverseDescription</code>, <code>rarityRating</code></td><td>texto</td><td>Dados de atribuição, se já os tiver</td></tr>
            <tr><td><code>notes</code>, <code>referenceUrl</code>, <code>referenceText</code></td><td>texto</td><td>Metadados opcionais (campos antigos de referência)</td></tr>
          </tbody>
        </table>

        <h4>Nomes alternativos das colunas</h4>
        <p>Se a sua folha de cálculo já usa outros cabeçalhos, a importação aceita-os sem ter de os mudar:</p>
        <table>
          <thead>
            <tr><th>Coluna</th><th>Também aceite</th></tr>
          </thead>
          <tbody>
            <tr><td><code>name</code></td><td><code>coinName</code>, <code>title</code></td></tr>
            <tr><td><code>ruler</code></td><td><code>emperor</code>, <code>issuer</code></td></tr>
            <tr><td><code>era</code></td><td><code>date</code></td></tr>
            <tr><td><code>weightGrams</code>, <code>diameterMm</code></td><td><code>weight</code>/<code>weight_g</code>, <code>diameter</code>/<code>diameter_mm</code></td></tr>
            <tr><td><code>grade</code></td><td><code>condition</code></td></tr>
            <tr><td><code>purchasePrice</code>, <code>currentValue</code></td><td><code>pricePaid</code>, <code>estimatedValue</code></td></tr>
            <tr><td><code>purchaseDate</code></td><td><code>acquiredDate</code></td></tr>
            <tr><td><code>purchaseLocation</code></td><td><code>store</code>, <code>dealer</code></td></tr>
            <tr><td><code>vendorSku</code>, <code>vendorInvoice</code></td><td><code>sku</code>/<code>vendorCode</code>, <code>invoice</code>/<code>invoiceNumber</code></td></tr>
            <tr><td><code>rarityRating</code></td><td><code>reference</code>, <code>catalogReference</code></td></tr>
            <tr><td><code>referenceUrl</code></td><td><code>url</code></td></tr>
            <tr><td><code>isWishlist</code></td><td><code>wishlist</code></td></tr>
          </tbody>
        </table>
        <p>As linhas sem <code>name</code> são ignoradas e a importação indica quantas foram ignoradas.</p>

        <h4>Exemplo de CSV</h4>
        <pre>name,theme,material,denomination,ruler,era,mint,weightGrams,diameterMm,grade,purchasePrice,currentValue,purchaseDate,purchaseLocation,isWishlist
2 Euro 2007 EU Presidency,Europe,Bimetallic,2 Euro,Portugal,modern,Lisbon,8.5,25.75,UNC,3,4,2024-03-15,Coin shop,false
1 Escudo 1986,,Nickel brass,1 Escudo,Portugal,modern,Lisbon,1.7,16,VF,0.5,1,2025-01-20,Local show,false</pre>

        <h4>Onde estão as coisas nas Definições</h4>
        <table>
          <thead>
            <tr><th>Separador</th><th>O que contém</th></tr>
          </thead>
          <tbody>
            <tr><td><strong>Conta</strong></td><td>Perfil e palavra-passe</td></tr>
            <tr><td><strong>Aparência</strong></td><td>Tema, idioma e preferências de apresentação</td></tr>
            <tr><td><strong>Dados</strong></td><td>Localizações personalizadas de casas da moeda</td></tr>
            <tr><td><strong>Ferramentas</strong></td><td>Definições do processador de imagens</td></tr>
            <tr><td><strong>Conversas</strong></td><td>Conversas guardadas com o agente</td></tr>
            <tr><td><strong>Cópias de segurança</strong></td><td>Importação da coleção, exportação ZIP, exportação do catálogo em PDF, modelo CSV</td></tr>
            <tr><td><strong>Ajuda</strong></td><td>Este guia</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Usar as funcionalidades da Orla Numis</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>A Orla Numis permite catalogar a coleção, planear aquisições, partilhar com outros colecionadores e pesquisar com ajuda de IA. Estes fluxos são opcionais: comece por importar a coleção ou pela Captura rápida e ative as integrações quando precisar.</p>

        <h4>Registo rápido</h4>
        <ul>
          <li><strong>Por onde começar</strong> — Os dois fluxos de registo estão em <strong>Identificar moeda</strong> no menu; a lista de rascunhos é a ação <strong>Todos os rascunhos</strong> nessa página.</li>
          <li><strong>Identificação de moedas</strong> — Fotografe uma moeda ou uma cápsula de certificação (NGC), reveja os dados extraídos e guarde o resultado na coleção ou na lista de desejos. <strong>Identificar moeda → Histórico de análises</strong> guarda as identificações aprofundadas anteriores, incluindo os resultados e as consultas a cada fornecedor.</li>
          <li><strong>Notas por voz</strong> — Nos navegadores compatíveis, use <strong>Ditar notas</strong> na identificação rápida ou na Análise aprofundada de uma moeda guardada, reveja a transcrição (no idioma da interface) e submeta com a ação habitual. O fornecedor do navegador ou do dispositivo pode processar o áudio; a Orla Numis não o guarda. Pode sempre escrever.</li>
          <li><strong>Captura rápida</strong> — Guarde fotografias e notas tiradas numa feira como rascunhos, retome-os mais tarde e promova um rascunho completo para a coleção ou para a lista de desejos. Os rascunhos ficam fora dos totais da coleção, da lista de desejos, das estatísticas e da saúde até serem promovidos.</li>
        </ul>

        <h4>Partilha e descoberta</h4>
        <ul>
          <li><strong>Alertas de pesquisa da lista de desejos</strong> — Guarde critérios de pesquisa, execute alertas de forma agendada ou manual, reveja os candidatos, rejeite as más correspondências e converta os candidatos aceites em itens da lista de desejos.</li>
          <li><strong>Saúde da coleção</strong> — Use as vistas de saúde nas Estatísticas para acompanhar a pontuação, imagens em falta, lacunas de metadados, lacunas de análise por IA e melhorias sugeridas. Também pede o tema e a casa da moeda no mapa, por último e sem mexer na pontuação; no fim da página, <strong>Completar dados</strong> propõe o que falta a muitas peças de uma vez, com um separador para os temas (pelo nome) e outro para os sistemas monetários (pelo tipo do Numista a que a peça está ligada, sem gastar pedidos, ou pelo país e pelo ano). Escolher «Sem tema» ou «Sistema monetário em falta» leva-o lá. Os sistemas do Numista ficam sempre com o nome em português.</li>
          <li><strong>Mapa das casas da moeda</strong> — Use Estatísticas → Mapa para ver as localizações das casas da moeda e a distribuição geográfica das moedas com casa da moeda associada.</li>
        </ul>

        <h4 data-testid="help-coin-copilot">Coin Copilot (beta)</h4>
        <ul>
          <li><strong>O que é</strong> — Quando o administrador ativa o Coin Copilot, o mesmo painel de conversa planeia vários passos, usa ferramentas só de leitura (pesquisas na coleção, em comerciantes, em leilões e de tendências de preços) e depois responde. Nunca altera as suas moedas, a lista de desejos nem compras.</li>
          <li><strong>Como o reconhecer</strong> — A conversa mostra a etiqueta <strong>Beta · Coin Copilot</strong>, uma lista de passos enquanto trabalha e um cartão de evidências das fontes para cada pesquisa. Sem essa etiqueta está a usar o Agente de moedas original, descrito abaixo.</li>
          <li><strong>Perguntas e resultados</strong> — Pode fazer uma pausa para pedir esclarecimentos quando o pedido é ambíguo. As pesquisas de mercado devolvem 5 anúncios por predefinição; peça mais para obter até 10.</li>
          <li><strong>Limitações</strong> — A pesquisa de feiras de moedas ainda não está disponível no Copilot. A Análise aprofundada a partir da conversa só funciona se o administrador o permitir.</li>
          <li><strong>Saber mais</strong> — Consulte o guia do colecionador <em>How Coin Copilot Works</em> na documentação do projeto.</li>
        </ul>

        <h4>Agente de moedas</h4>
        <ul>
          <li><strong>Agente de moedas</strong> — Quando o Coin Copilot está desligado, abra a conversa em <strong>Agente</strong> no menu (ou no botão arrastável no modo PWA) para pesquisar anúncios, encontrar feiras, fazer perguntas sobre o portefólio ou pedir ajuda a arrumar a coleção, por exemplo que moedas não têm tema ou não têm a casa da moeda no mapa.</li>
          <li><strong>Sugestões iniciais</strong> — O painel inclui exemplos de aquisição e uma sugestão de arrumação para moedas sem tema.</li>
        </ul>

        <h4>Conjuntos</h4>
        <ul>
          <li><strong>Tipos de conjunto</strong> — Crie um conjunto a partir do catálogo de comemorativas ou de um desafio (uma lista das moedas a encontrar), por filtros (as moedas que correspondam entram sozinhas), escolhendo as moedas uma a uma, ou como objetivo em que os itens da lista de desejos representam o que falta.</li>
          <li><strong>Completude</strong> — Os conjuntos do catálogo, dos desafios e de objetivo mostram quanto já tem.</li>
        </ul>

        <h4>Vistas de estatísticas</h4>
        <ul>
          <li><strong>Resumo</strong> — Totais da coleção, classificações, gráficos de distribuição e visão geral do portefólio.</li>
          <li><strong>Cronologia e Mapa</strong> — Histórico cronológico da coleção e geografia das casas da moeda das moedas mapeadas.</li>
          <li><strong>Saúde</strong> — Indicadores de imagens em falta, lacunas de metadados, lacunas de análise por IA, avaliações desatualizadas e sugestões de arrumação.</li>
        </ul>

        <h4>Assistentes de IA</h4>
        <ul>
          <li><strong>Análise da moeda</strong> — Execute a análise por modelo de visão sobre as fotografias do anverso/reverso na página de detalhe, para ajudar na atribuição e na descrição.</li>
          <li><strong>Identificação aprofundada</strong> — Identificação mais demorada com vários fornecedores; os resultados e as consultas de cada tarefa ficam em <strong>Identificar moeda → Histórico de análises</strong>.</li>
          <li><strong>Assistente de classificação</strong> — Estime o grau de conservação a partir de fotografias. Trate-o como uma segunda opinião, não como substituto de uma classificação profissional.</li>
          <li><strong>Tendências de preços</strong> — Análise da tendência de mercado de uma moeda ou tipo.</li>
          <li><strong>Análise de lacunas</strong> — Sugestões do que falta na coleção, com base no que já tem.</li>
          <li><strong>Guia de fotografia</strong> — Comentários sobre a qualidade das imagens, para que a nova fotografia corrija o que interessa.</li>
          <li><strong>Lotes semelhantes</strong> — Encontre lotes de leilão que correspondam a uma moeda ou a um item da lista de desejos.</li>
        </ul>

        <h4>Organizar</h4>
        <ul>
          <li><strong>Operações em lote</strong> — Entre no modo de seleção na barra da coleção para juntar várias moedas (ou notas) a um conjunto, dar-lhes o mesmo grau, tema, raridade ou apresentação (só as moedas), pô-las na lista de trocas ou eliminá-las, de uma vez, sem abrir cada uma. Quando a pesquisa tem mais do que uma página, <strong>Selecionar as N moedas</strong> escolhe todas as que encontra, não só as da página. Mudar a pesquisa ou um filtro desmarca as selecionadas (mudar de página não), e alterar 20 ou mais de uma vez pede confirmação. Depois de cada alteração, o aviso mostra <strong>Anular</strong> durante 10 segundos, para repor o que cada uma tinha (eliminar não se anula).</li>
          <li><strong>Lista de Trocas</strong> — As moedas e notas com quantidade acima de 1 aparecem na <strong>Lista de Trocas</strong> do menu, prontas a partilhar com outros colecionadores. Para trocar uma que tem uma só vez, selecione-a na galeria e escolha <strong>Lista de trocas</strong>: fica lá com todos os exemplares, até lhe tirar a marca. Na galeria, essas peças têm o ícone das trocas, e o filtro <strong>Só na lista de trocas</strong> mostra todas as da lista; <strong>Ver na galeria</strong>, na própria lista, abre-a assim.</li>
        </ul>

        <h4>Cópias de segurança e exportação</h4>
        <ul>
          <li><strong>Exportar ZIP</strong> — <strong>Definições → Cópias de segurança</strong> exporta a coleção completa, incluindo imagens, num arquivo que pode ser restaurado.</li>
          <li><strong>Exportar PDF</strong> — Gere, no mesmo separador, um catálogo para seguro e proveniência com fotografias e dados estruturados.</li>
          <li><strong>Importar</strong> — O mesmo separador importa uma cópia de segurança JSON, um CSV ou uma coleção exportada do uCoin, e disponibiliza o modelo CSV descrito acima em Primeiros passos.</li>
          <li><strong>Conversas guardadas</strong> — <strong>Definições → Conversas</strong> guarda as conversas anteriores com o agente para as reabrir ou eliminar.</li>
        </ul>

        <h4>Captura, imagens e utilização offline</h4>
        <ul>
          <li><strong>Captura com a câmara</strong> — A Captura rápida, a identificação de moedas e os carregamentos de imagens só ligam a câmara depois de tocar numa ação de câmara.</li>
          <li><strong>Ferramentas de imagem</strong> — Anexe imagens carregadas ou URLs colados, use variantes de imagem responsivas, remova fundos, recorte moedas e extraia texto de cartões de loja ou certificados.</li>
          <li><strong>PWA/offline</strong> — Instale a Orla Numis como PWA para ter navegação ao estilo de aplicação móvel, leitura offline, navegação na coleção em cache e um botão do agente arrastável.</li>
        </ul>

        <h4>Alertas</h4>
        <ul>
          <li><strong>Revisão de alertas</strong> — Os alertas de pesquisa da lista de desejos criam execuções com candidatos para rever.</li>
        </ul>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">O que colecionar</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>A Orla Numis foi feita para moedas modernas e notas: o euro, o escudo e os réis, as moedas do mundo e as notas de banco. Eis as principais áreas e o que as distingue.</p>
        <h4>Euro de circulação</h4>
        <ul>
          <li><strong>Oito valores</strong> — 1, 2 e 5 cêntimos (aço revestido de cobre), 10, 20 e 50 cêntimos (ouro nórdico), 1 e 2 euros (bimetálicas).</li>
          <li><strong>Duas faces</strong> — a face comum, igual em todos os países, e a face nacional, desenhada por cada país. Uma moeda circula em toda a área do euro, seja qual for a sua face nacional.</li>
          <li><strong>Quem emite</strong> — os países da área do euro e, por acordo, Andorra, Mónaco, São Marino e Vaticano, que cunham poucas moedas e por isso são as mais procuradas.</li>
        </ul>
        <h4>Moedas comemorativas de 2 euros</h4>
        <p>Desde 2004, os países podem dar à face nacional da moeda de 2 euros um desenho comemorativo. Têm curso legal em toda a área do euro, por isso aparecem no troco.</p>
        <ul>
          <li><strong>Quantas</strong> — cada país pode emitir duas por ano, além das emissões conjuntas de todos os países, como as dos 50 anos do Tratado de Roma (2007), dos dez anos do euro (2012) e dos 35 anos do Erasmus (2022).</li>
          <li><strong>Versões</strong> — a mesma comemorativa sai em rolos para circulação e, para colecionadores, em coincard, BNC ou Proof.</li>
          <li><strong>Tema</strong> — na Orla Numis, o campo <strong>Tema</strong> (Desporto, Fauna, Personalidades…) junta as comemorativas pelo que mostram, e as galerias filtram por ele. Ao adicionar uma peça sem tema, a app escolhe-o pelo nome (por exemplo, «Jogos Olímpicos» dá Desporto); pode mudá-lo depois.</li>
        </ul>
        <h4>Moedas de coleção</h4>
        <p>Moedas de valores faciais próprios (em Portugal, por exemplo, 5, 7,50 ou 10 euros), muitas de prata ou de ouro. Só têm curso legal no país que as emite e vendem-se acima do valor facial, na casa da moeda ou em lojas numismáticas.</p>
        <h4>Escudos e réis</h4>
        <ul>
          <li><strong>Réis</strong> — a moeda de Portugal até à República; os conjuntos incluem um desafio com os tipos em réis de 1835 a 1910.</li>
          <li><strong>Escudo</strong> — de 1911 até ao euro, a 1000 réis por escudo; na troca para o euro, 200,482 escudos valiam um euro. Muitos colecionadores juntam as moedas de cada período da República.</li>
          <li><strong>Períodos</strong> — com Portugal escolhido, o filtro <strong>Período</strong> da galeria divide as moedas como o uCoin: União Europeia (Euro), República Portuguesa 1986–2001, 1969–1986 e 1910–1969, e os períodos do Reino.</li>
        </ul>
        <h4>Notas</h4>
        <ul>
          <li><strong>Galeria própria</strong> — as notas têm a sua galeria, com a série, o número de série, as assinaturas, o impressor e o tamanho.</li>
          <li><strong>Notas de substituição</strong> — impressas para substituir as que saíram com defeito; são mais escassas e o número de série distingue-as.</li>
          <li><strong>Espécimes</strong> — notas com «SPECIMEN» ou «ESPÉCIME» impresso, feitas para bancos e arquivos; não têm valor facial.</li>
          <li><strong>Notas de recordação</strong> — como as notas de 0 euros: parecem notas, mas não são dinheiro. A Orla Numis guarda-as como recordação.</li>
        </ul>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Por onde começar:</strong> as 2 euros comemorativas do troco. Custam o valor facial, cada uma tem uma história e o catálogo da Orla Numis mostra as que lhe faltam.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Estado de conservação</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>O grau descreve o desgaste da moeda e pesa muito no seu valor. Os anúncios e o Numista usam as abreviaturas internacionais, em inglês:</p>
        <table>
          <thead>
            <tr><th>Grau</th><th>Abreviatura</th><th>Descrição</th></tr>
          </thead>
          <tbody>
            <tr><td>Good</td><td>G</td><td>Muito gasta; o desenho vê-se em contorno, a legenda em parte.</td></tr>
            <tr><td>Very Good</td><td>VG</td><td>Desgaste forte, mas os elementos principais distinguem-se.</td></tr>
            <tr><td>Fine</td><td>F</td><td>Desgaste moderado; a maior parte do desenho e da legenda legível.</td></tr>
            <tr><td>Very Fine</td><td>VF</td><td>Desgaste ligeiro nos pontos altos; os pormenores nítidos.</td></tr>
            <tr><td>Extremely Fine</td><td>XF / EF</td><td>Desgaste mínimo, só nos pontos mais altos.</td></tr>
            <tr><td>About Uncirculated</td><td>AU</td><td>Apenas vestígios de circulação; quase todo o brilho de origem.</td></tr>
            <tr><td>Uncirculated</td><td>UNC</td><td>Nunca circulou: sem desgaste, ainda que possa ter marcas de saco.</td></tr>
          </tbody>
        </table>
        <h4>Termos usados em Portugal</h4>
        <p>Os comerciantes e leiloeiras portugueses usam também termos próprios, que correspondem aproximadamente a: <strong>REG</strong> (regular) ≈ G, <strong>BC</strong> (bem conservada) ≈ F, <strong>MBC</strong> (muito bem conservada) ≈ VF, <strong>Bela</strong> ≈ XF, <strong>Soberba</strong> ≈ UNC e <strong>FDC</strong> (flor de cunho) para uma moeda perfeita.</p>
        <h4>Acabamentos</h4>
        <table>
          <thead>
            <tr><th>Acabamento</th><th>O que é</th></tr>
          </thead>
          <tbody>
            <tr><td>Circulação</td><td>Cunhada para o dia a dia; num rolo do banco pode estar UNC.</td></tr>
            <tr><td>BNC / BU</td><td>«Brillant non circulé»: cunhagem mais cuidada, vendida em carteira ou coincard.</td></tr>
            <tr><td>Proof</td><td>Cunhos polidos: campos espelhados e relevo fosco; vendida em estojo.</td></tr>
          </tbody>
        </table>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Na Orla Numis</strong>, o grau decide que preço do Numista dá o valor da moeda (G, VG, F, VF, XF, AU ou UNC). Pode escrevê-lo em português (MBC, Bela…); as moedas sem grau, ou em Proof, ficam sem esse preço.</p>
        <h4>Certificação</h4>
        <p>A NGC e a PCGS (moedas) e a PMG (notas) autenticam e classificam numa escala de 1 a 70, e selam a peça numa cápsula com número de certificado. Compensa nas peças caras; para as comemorativas comuns, o custo é maior do que o ganho.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Catálogos de referência</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Um catálogo dá a cada tipo de moeda ou nota um número, para que todos falem da mesma peça. Os mais usados para moedas modernas e notas:</p>
        <table>
          <thead>
            <tr><th>Catálogo</th><th>Nome</th><th>Âmbito</th></tr>
          </thead>
          <tbody>
            <tr><td><strong>Numista</strong></td><td>Numista (N#)</td><td>Catálogo colaborativo e gratuito de moedas e notas do mundo, com fotografias, tiragens e preços. Integrado na Orla Numis.</td></tr>
            <tr><td><strong>KM</strong></td><td>Standard Catalog of World Coins</td><td>O catálogo Krause-Mishler das moedas do mundo; o número mais citado nos anúncios.</td></tr>
            <tr><td><strong>Y</strong></td><td>Yeoman</td><td>Números de R. S. Yeoman, ainda usados para alguns países e períodos.</td></tr>
            <tr><td><strong>Pick</strong></td><td>Standard Catalog of World Paper Money</td><td>A referência das notas do mundo, iniciada por Albert Pick.</td></tr>
            <tr><td><strong>Gomes</strong></td><td>Moedas Portuguesas</td><td>O catálogo de Alberto Gomes das moedas portuguesas, o mais usado em Portugal.</td></tr>
          </tbody>
        </table>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Para começar</strong> não precisa de livros: o <a href="https://en.numista.com" target="_blank" rel="noopener">Numista</a> e o <a href="https://en.ucoin.net" target="_blank" rel="noopener">uCoin</a> são gratuitos e indicam também os números KM e Pick.</p>
        <h4>Como ler uma referência</h4>
        <ul>
          <li><strong>KM# 631</strong> — o tipo 631 desse país no catálogo Krause-Mishler.</li>
          <li><strong>N# 1234</strong> — o tipo 1234 do Numista; a página do tipo tem o número no endereço.</li>
          <li><strong>Pick 180</strong> — a nota 180 do Pick do país em causa (a numeração recomeça em cada país).</li>
        </ul>
        <p>Na ficha da moeda, a secção <strong>Referências de catálogo</strong> guarda o catálogo e o número. Os campos antigos <code>referenceUrl</code>/<code>referenceText</code> continuam a servir para a ligação a um anúncio.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Ler uma moeda e uma nota</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Saber onde olhar ajuda a identificar uma peça e a encontrar as variantes que valem mais.</p>
        <h4>Moedas de euro</h4>
        <table>
          <thead>
            <tr><th>Elemento</th><th>O que diz</th></tr>
          </thead>
          <tbody>
            <tr><td>Face nacional</td><td>O país que a emitiu; a face comum só diz o valor.</td></tr>
            <tr><td>Ano</td><td>O ano de cunhagem, que pode ser diferente do da comemoração.</td></tr>
            <tr><td>Marca da casa da moeda</td><td>Alguns países cunham em várias casas: as alemãs têm A, D, F, G ou J; as gregas de 2002 com S, F ou E foram cunhadas na Finlândia, em França e em Espanha.</td></tr>
            <tr><td>Bordo</td><td>Na de 2 euros, a inscrição do bordo muda de país para país.</td></tr>
          </tbody>
        </table>
        <h4>Notas de euro</h4>
        <table>
          <thead>
            <tr><th>Elemento</th><th>O que diz</th></tr>
          </thead>
          <tbody>
            <tr><td>Série</td><td>A primeira série (2002) ou a série «Europa» (desde 2013), com o retrato de Europa na marca de água.</td></tr>
            <tr><td>Assinatura</td><td>O presidente do BCE: Duisenberg, Trichet, Draghi ou Lagarde.</td></tr>
            <tr><td>Número de série</td><td>Na primeira série, a letra inicial diz o país (M é Portugal); na série «Europa», diz a gráfica que a imprimiu.</td></tr>
          </tbody>
        </table>
        <h4>Notas do Banco de Portugal</h4>
        <ul>
          <li><strong>Chapa</strong> — cada desenho de nota tem um número de chapa («Chapa 13»), que a Orla Numis guarda em <strong>Série ou emissão</strong>.</li>
          <li><strong>Data de emissão</strong> — a mesma chapa saiu em várias datas, e algumas são bem mais escassas.</li>
          <li><strong>Assinaturas</strong> — as do governador e dos administradores mudam com as datas e distinguem as variantes.</li>
        </ul>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Dica:</strong> numa nota ligada ao Numista, escolha a emissão pela data e pelas assinaturas; as assinaturas, o número Pick e a data impressa ficam preenchidos.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Comprar e trocar</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Onde encontrar</h4>
        <ul>
          <li><strong>No troco e em rolos</strong> — as comemorativas de 2 euros e as moedas correntes, ao valor facial.</li>
          <li><strong>Casas da moeda</strong> — a INCM (Imprensa Nacional-Casa da Moeda), a Monnaie de Paris, a Münze Österreich e outras vendem as suas moedas de coleção, coincards e conjuntos.</li>
          <li><strong>Lojas numismáticas e feiras</strong> — para ver as peças na mão e conversar com quem sabe.</li>
          <li><strong>Leilões e mercados online</strong> — com mais escolha e mais riscos; prefira vendedores com boa avaliação e devolução.</li>
          <li><strong>Trocas</strong> — o Numista e o uCoin têm listas de trocas entre colecionadores; na Orla Numis, as moedas e notas com quantidade acima de 1 formam a sua lista de repetidas para trocar.</li>
        </ul>
        <h4>O que ver antes de comprar</h4>
        <ul>
          <li><strong>A fotografia da própria peça</strong> — não uma imagem de catálogo.</li>
          <li><strong>O grau</strong> — compare com as fotografias do Numista para o mesmo grau.</li>
          <li><strong>A apresentação</strong> — uma moeda tirada do coincard ou do estojo vale menos do que inteira.</li>
          <li><strong>O preço de referência</strong> — os preços do Numista e os vendidos recentemente, não os pedidos.</li>
          <li><strong>A tiragem</strong> — uma tiragem pequena explica um preço alto; uma comum, não.</li>
        </ul>
        <h4>Quanto pode valer</h4>
        <table>
          <thead>
            <tr><th>Peça</th><th>O que esperar</th></tr>
          </thead>
          <tbody>
            <tr><td>Comemorativa comum, do troco</td><td>O valor facial; um pouco mais em UNC.</td></tr>
            <tr><td>Coincard ou BNC</td><td>Algumas vezes o valor facial, conforme a tiragem.</td></tr>
            <tr><td>Proof em estojo</td><td>Mais, sobretudo as de prata e de tiragem pequena.</td></tr>
            <tr><td>Microestados</td><td>Mónaco, Vaticano, São Marino e Andorra valem quase sempre acima do facial; a de 2 euros de Mónaco de 2007 (Grace Kelly) é das mais caras.</td></tr>
            <tr><td>Erros de cunhagem</td><td>Só os verdadeiros, e depois de confirmados; a maioria das «moedas com erro» à venda tem apenas desgaste ou estragos.</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Cuidados a ter</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Falsificações e burlas</h4>
        <ul>
          <li><strong>«Esta moeda de 2 euros vale milhares»</strong> — anúncios e notícias assim falam quase sempre de moedas comuns, que valem o facial. Confirme no Numista.</li>
          <li><strong>Moedas «douradas» ou coloridas</strong> — são moedas comuns pintadas ou banhadas depois de cunhadas, vendidas como raras. Não têm valor numismático.</li>
          <li><strong>2 euros falsos</strong> — circulam. Confirme o peso (8,5 g) e o diâmetro (25,75 mm), a nitidez do desenho e a junção entre o anel e o centro.</li>
          <li><strong>Notas falsas</strong> — siga o conselho do BCE: tocar, observar, inclinar. Sinta o relevo, veja a marca de água e o fio de segurança contra a luz e incline para ver o holograma e o número que muda de cor.</li>
          <li><strong>Graus exagerados</strong> — «UNC» numa moeda com desgaste é comum. Aprenda a classificar com as fotografias de referência.</li>
          <li><strong>Cápsulas falsas</strong> — também há cápsulas NGC, PCGS e PMG falsificadas: confirme o número do certificado no site do serviço.</li>
        </ul>
        <h4>Conservar a coleção</h4>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-warning bg-status-error-tint px-[0.85rem] py-[0.6rem] text-body text-text-primary">🚫 <strong>Nunca limpe uma moeda.</strong> Escovar, polir ou usar produtos de limpeza deixa riscos e tira o brilho de origem, e uma moeda limpa vale muito menos.</p>
        <ul>
          <li><strong>Pegue pelo bordo</strong> — de preferência com luvas de algodão ou de nitrilo; os dedos deixam marcas que se tornam manchas.</li>
          <li><strong>Sem PVC</strong> — carteiras e folhas de PVC mole libertam químicos que mancham as moedas. Use cápsulas, carteiras 2x2 de cartão ou álbuns sem PVC.</li>
          <li><strong>Notas</strong> — guarde-as planas, em bolsas de poliéster, sem as dobrar, sem clipes e sem fita-cola.</li>
          <li><strong>Local</strong> — fresco, seco e escuro; a humidade e as variações de temperatura estragam metal e papel.</li>
          <li><strong>Coincards e estojos</strong> — não os abra: a moeda vale mais na apresentação de origem.</li>
        </ul>
        <h4>Resumo dos sinais de alerta</h4>
        <table>
          <thead>
            <tr><th>🚩 Sinal de alerta</th><th>O que significa</th></tr>
          </thead>
          <tbody>
            <tr><td>Preço muito acima do Numista para uma moeda comum</td><td>Burla ou engano: as comuns valem o facial</td></tr>
            <tr><td>Preço muito abaixo para uma rara</td><td>Provavelmente falsa</td></tr>
            <tr><td>Peso ou diâmetro errados</td><td>Falsificação</td></tr>
            <tr><td>Cor ou brilho pouco naturais</td><td>Moeda pintada, banhada ou limpa</td></tr>
            <tr><td>Fotografia de catálogo em vez da peça</td><td>Não sabe o que vai receber</td></tr>
            <tr><td>Sem devolução</td><td>O vendedor não confia no que vende</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Recursos úteis</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Catálogos e sites oficiais</h4>
        <ul>
          <li><a href="https://en.numista.com" target="_blank" rel="noopener"><strong>Numista</strong></a> — catálogo de moedas e notas do mundo, com preços e trocas (integrado nesta aplicação)</li>
          <li><a href="https://en.ucoin.net" target="_blank" rel="noopener"><strong>uCoin</strong></a> — catálogo e gestor de coleções; a Orla Numis importa coleções do uCoin</li>
          <li><a href="https://www.ecb.europa.eu" target="_blank" rel="noopener"><strong>Banco Central Europeu</strong></a> — as moedas comemorativas de cada ano e os elementos de segurança das notas</li>
          <li><a href="https://www.bportugal.pt" target="_blank" rel="noopener"><strong>Banco de Portugal</strong></a> — as notas e moedas portuguesas, do escudo ao euro</li>
          <li><a href="https://www.incm.pt" target="_blank" rel="noopener"><strong>INCM</strong></a> — as moedas de coleção portuguesas e o seu calendário de emissões</li>
        </ul>
        <h4>Comunidades</h4>
        <ul>
          <li><a href="https://en.numista.com/forum/" target="_blank" rel="noopener"><strong>Fórum do Numista</strong></a> — identificação, trocas e notícias, com secções por país</li>
          <li><a href="https://www.reddit.com/r/coins/" target="_blank" rel="noopener"><strong>r/coins</strong></a> — comunidade no Reddit para identificação e conversa</li>
          <li><a href="https://www.reddit.com/r/banknotes/" target="_blank" rel="noopener"><strong>r/banknotes</strong></a> — o mesmo, para notas</li>
        </ul>
        <h4>Livros</h4>
        <ul>
          <li><em>Standard Catalog of World Coins</em> (Krause) — os números KM, em volumes por século</li>
          <li><em>Standard Catalog of World Paper Money</em> (Pick) — as notas do mundo</li>
          <li><em>Moedas Portuguesas e do Território Português antes da Fundação da Nacionalidade</em>, de Alberto Gomes — as moedas portuguesas e os seus valores</li>
        </ul>
      </div>
    </details>
  </section>
</template>
