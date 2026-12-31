# Folheia

Experimente a leitura automática e um controle de páginas pelo celular. A demonstração funciona no navegador, em português, com dois contos originais.

**O endereço principal mostra uma simulação.** Há também um [plugin experimental para KOReader](#plugin-para-koreader) e um [leitor web](https://folheia-eight.vercel.app/k) que abre os dois contos. Ambos podem usar o [controle pelo celular](https://folheia-eight.vercel.app/i). O Folheia não acessa a conta Amazon, não altera o firmware e não comanda o leitor original ou o Kindle Unlimited.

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

## Ritmo e temporizador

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

## Limites da integração

O leitor web só pode controlar a página aberta no navegador. Não há integração com a leitura nativa do Kindle ou com o Kindle Unlimited. O teste em navegadores não confirma compatibilidade em um aparelho físico.

O projeto é independente e não tem vínculo com a Amazon ou a Apple.
