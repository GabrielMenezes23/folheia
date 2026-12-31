# Folheia

Use o celular ou tablet para virar as páginas de um livro aberto no leitor original do Kindle. Você pode avançar, voltar, escolher um intervalo ou deixar o Folheia aprender seu ritmo.

**[Baixar Folheia para Kindle 0.5.2](https://github.com/GabrielMenezes23/folheia/releases/download/v0.5.2/Folheia-Kindle-0.5.2.zip)** · **[Abrir controle no celular](https://folheia-eight.vercel.app/i)** · [Experimentar a demonstração](https://folheia-eight.vercel.app/)

## Antes de instalar

O controle do leitor da Amazon é experimental e requer um Kindle com jailbreak e um iniciador compatível com atalhos de biblioteca. A versão 0.5.1 foi usada em um Kindle de 11ª geração com firmware 5.19.2.0.1. A compatibilidade pode variar. O KOReader é opcional.

1. [KindleModding · Jailbreaking Wizard](https://kindlemodding.org/jailbreak-wizard.html) ajuda a identificar qual guia se aplica ao modelo e à versão do sistema.
2. [KindleModding · Véra](https://kindlemodding.org/jailbreaking/Vera/) é a referência específica para aparelhos que o assistente encaminha ao Véra. Consulte esse segundo link somente se ele for indicado para o seu aparelho.

Esses guias são mantidos pela comunidade. O pacote do Folheia não desbloqueia o Kindle. Faça uma cópia dos seus documentos antes de alterar o dispositivo. Se o aparelho já abre atalhos de aplicativos pela biblioteca, siga para a instalação.

## Instalar ou atualizar pelo USB

1. Feche o Folheia. Baixe **Folheia-Kindle-0.5.2.zip** pelo computador e extraia o arquivo. Os pacotes *Source code* são para desenvolvimento.
2. Conecte o Kindle por USB. Copie as pastas **documents** e **extensions** para a raiz do Kindle, mesclando com as existentes. Se o computador oferecer substituir uma pasta inteira, copie apenas o arquivo e a subpasta abaixo. Ao atualizar, substitua somente arquivos do Folheia e preserve seus dados.

   ```text
   Kindle/
   ├── documents/Folheia-Kindle.sh
   └── extensions/folheia/
       ├── folheia
       ├── cacert.pem
       ├── config.xml
       ├── menu.json
       └── demais arquivos do pacote
   ```

3. Ejete o Kindle e desconecte o cabo. Na biblioteca, abra **Folheia Kindle**. Se o atalho não aparecer, verifique a estrutura acima e a compatibilidade do iniciador. Também há uma entrada **Folheia Kindle** no menu de extensões compatível.

## Conectar e ler

1. Deixe os dois aparelhos com internet. Abra [folheia-eight.vercel.app/i](https://folheia-eight.vercel.app/i) no navegador do celular ou tablet. Não é necessário cadastrar uma conta.
2. Digite o PIN de seis dígitos exibido pelo Kindle em até dois minutos. Compare os quatro números nos dois aparelhos. Só autorize no Kindle se forem iguais.
3. Quando a janela fechar, abra um livro na biblioteca da Amazon. Feche os menus e espere **Livro detectado** no celular. Teste as setas → e ← antes de ligar o automático.
4. Escolha **Tempo por página** e **Parar após**, ou ative **Adaptar ao meu ritmo** ao começar uma página. Nesse modo, avance pela seta do celular ao terminar cada uma das três primeiras páginas. Contam intervalos de 8 segundos a 3 minutos. O automático começa com a mediana dos três tempos. Antecipar uma virada encurta o intervalo e voltar logo após uma virada dá mais tempo.
5. Toque em **Pausar** para parar as viradas ou em **Desconectar** para terminar. A sessão dura até uma hora e o controle nativo se encerra após três minutos sem detectar um livro.

<img src="docs/ritmo.png" alt="Controle em um celular medindo a segunda de três páginas" width="300">

### Perguntas frequentes

**Posso usar vários aparelhos?** Cada Kindle gera seu PIN e aceita um controle por sessão. Vários pares podem usar o site. Para trocar de celular ou tablet, desconecte o atual e gere outro PIN. Não compartilhe códigos ou fotos da tela de conexão.

**Serve para meus livros?** Abra o livro no leitor da Amazon. O Folheia envia apenas comandos de página à janela de leitura reconhecida. O acesso ao conteúdo, inclusive de assinaturas, continua a cargo da Amazon. O aplicativo não pede sua conta nem transmite o título, a capa ou o texto do livro. A confirmação indica que o comando foi processado, sem verificar a imagem da tela.

**Apareceu “Aguardando leitura” ou “Sincronizando…”?** Confira a internet nos dois aparelhos e feche menus do livro. Se o controle não voltar, desconecte, reabra Folheia Kindle e use um PIN novo. Cada sessão usa dados temporários na Vercel e pode terminar antes se o cache for descartado. O Wi-Fi ativo pode aumentar o consumo de bateria.

**Como remover?** Desconecte e feche o aplicativo. Guarde uma cópia de `extensions/folheia` caso tenha arquivos de versões antigas. Remova apenas `documents/Folheia-Kindle.sh` e `extensions/folheia`.

## Outras formas de usar

O [leitor web](https://folheia-eight.vercel.app/k) contém dois contos originais e também aceita o [controle pelo celular](https://folheia-eight.vercel.app/i). O [simulador](https://folheia-eight.vercel.app/) funciona em uma única tela. Quem lê diretamente no KOReader pode escolher o plugin separado.

## Plugin para KOReader

O pacote `folheia.koplugin` requer um aparelho com KOReader já instalado e funcionando. Não é uma atualização do Kindle. O Kindle original não instala esse ZIP pelo Send to Kindle. Nenhuma etapa do plugin faz o desbloqueio do aparelho.

### Instalar com o KOReader já disponível

1. Se já usa o [Storefront](https://github.com/ultimatejimmy/storefront.koplugin), selecione **Install plugin from GitHub**. Preencha **Repository owner** com `GabrielMenezes23` e **Repository name** com `folheia`. Confira o nome do plugin antes de confirmar. A disponibilidade da opção depende da versão do Storefront.
2. Se preferir a cópia manual, com o KOReader fechado, extraia o ZIP de forma que o arquivo principal fique em `koreader/plugins/folheia.koplugin/main.lua`. Não substitua a pasta inteira de plugins. O arquivo `_meta.lua` deve ficar junto de `main.lua`.
3. Reinicie o KOReader, abra um EPUB ou PDF compatível e procure **Folheia** no menu de navegação do livro. Se necessário, ative-o no gerenciador de plugins. Desligue a função Autoturn do KOReader antes de iniciar o temporizador do Folheia.
4. Selecione 5 segundos e inicie a leitura para conferir a virada. O relógio de páginas funciona sem internet. Use **Pausar** para interromper. A suspensão interrompe a leitura automática e o controle remoto.

### Controle opcional

Com Wi-Fi e internet, use **Folheia → Conectar iPhone → Continuar** e abra [o controle](https://folheia-eight.vercel.app/i) no celular. Informe o PIN e compare os quatro algarismos antes de autorizar no leitor. O controle dura até uma hora. Desconecte-o quando não precisar. Se a rede cair, o temporizador local continua. O modo remoto consome mais bateria.

A versão do plugin envia apenas os dados de sessão, a página, o intervalo, o temporizador e o estado da leitura para o serviço HTTPS. Título, texto, nome de arquivo e capa ficam no aparelho. Troque os livros no KOReader. O plugin precisa de uma versão com LuaSec, certificados de confiança e subprocessos do KOReader para o modo remoto. Se o pareamento falhar, não desative as verificações de certificado.

Para remover, desconecte o controle, pause e desative o Folheia pelo gerenciador de plugins. Para apagar os arquivos, feche o KOReader e remova apenas `folheia.koplugin` da pasta de plugins.

**Validação** — O teste `luajit test/folheia.lua` usa interfaces simuladas do KOReader. `npm test` verifica o protocolo do serviço. Ainda falta validar a instalação, o consumo e as viradas em um Kindle físico.

## Dois aparelhos com o leitor web

1. No leitor web, escolha **Conectar iPhone**. No celular, informe o PIN de seis dígitos dentro de dois minutos.
2. Confira se os quatro números de confirmação são iguais e só então toque em **Autorizar iPhone** no leitor.
3. Mantenha as duas páginas abertas, com acesso à internet. Troque a página pelo celular e confira o resultado no leitor. Para desligar, escolha **Desconectar**.
4. **Salvar para leitura offline** tenta guardar os contos no cache de navegadores compatíveis. Pode não estar disponível no Kindle. A função remota sempre precisa de internet.

O serviço usa HTTPS e o cache temporário da Vercel para retransmitir comandos e o estado de leitura dos contos de exemplo. O PIN apenas solicita uma conexão. A autorização usa credenciais distintas em memória. A sessão expira em até uma hora e pode terminar antes se o cache for descartado. Em caso de perda de sessão, gere outro PIN. Não há acesso a fotos pessoais, arquivos da biblioteca ou comandos do sistema.

## Experimente a simulação na página inicial

1. Selecione **Iniciar leitura**. Use as setas do celular para avançar e voltar. No celular, alterne entre as abas **Kindle** e **iPhone**.
2. Em **Livros e capas**, escolha *O jardim da lua*. Observe a mudança no título, na capa e no número de páginas. Volte para *A casa das marés* para retomar a página anterior.
3. Escolha uma foto JPEG, PNG ou WebP de até 10 MB para personalizar um conto. A imagem fica em memória só nesta aba. **Restaurar capa original**, **Reiniciar** ou recarregar a página descarta a personalização.
4. Em **Ajustes**, desligue e ligue **Controle pelo iPhone**. Digite o PIN no iPhone simulado. Um PIN vale por dois minutos e muda depois de cinco erros. A página inicia com o controle já pareado.
5. Use **Como testar** para acelerar o relógio da leitura em 10×. O prazo do PIN permanece o mesmo.

### Ritmo e temporizador da simulação

- Defina um tempo de 5 a 300 segundos ou selecione **Ajustar ao meu ritmo**. As três primeiras viradas manuais de pelo menos dois segundos servem de amostra. O intervalo é a mediana dessas durações, com 10% de folga, dentro dos limites do painel.
- **Parar após** conta o tempo de leitura ativa. A demonstração pausa ao ir para segundo plano.
- O controle remoto e o leitor compartilham o estado em memória. Nenhum comando sai do navegador.
- Em navegadores compatíveis, um service worker guarda os arquivos públicos da prévia para as próximas visitas offline. As fotos escolhidas não entram nesse cache.

## Executar localmente

Por exemplo, na raiz do repositório, com Python 3 instalado, execute

```sh
python -m http.server 8000 --bind 127.0.0.1 --directory public
```

Abra [localhost:8000](http://localhost:8000) para a simulação estática. Para as rotas de dois aparelhos, use o ambiente da Vercel com a função em `api/sync.js`. Rode `npm ci` e `npm test` para testar a lógica de autorização e expiração localmente.

O aplicativo para o leitor da Amazon fica em [native](native). A [nota técnica](docs/sincronizacao.md) descreve o teste com 300 pares, os limites de capacidade e como compilar.

O projeto é independente e não tem vínculo com a Amazon ou a Apple.
