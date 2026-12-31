# Folheia

Experimente a leitura automática e um controle de páginas pelo celular. A demonstração funciona no navegador, em português, com dois contos originais.

**O endereço principal mostra a simulação em uma única aba.** Para testar o controle em aparelhos diferentes, abra [o leitor web](https://folheia-eight.vercel.app/k) em um navegador e [o controle](https://folheia-eight.vercel.app/i) no outro. O Folheia não instala software no sistema do Kindle, não acessa a conta Amazon e só vira as páginas dos contos do próprio site.

## Dois aparelhos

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
