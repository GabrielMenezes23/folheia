# Folheia

Experimente a leitura automática e um controle de páginas pelo celular. A demonstração funciona no navegador, em português, com dois contos originais.

**Esta é uma simulação em uma única aba.** Ela não acessa a conta Amazon, não controla um Kindle físico e não conecta dois navegadores. O PIN serve para testar a experiência de pareamento. A página é pública.

## Experimente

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

Abra [localhost:8000](http://localhost:8000). Não há dependências de execução ou variáveis de ambiente. A Vercel serve o diretório `public/`. A configuração de cabeçalhos fica em `vercel.json`.

## Limites da integração

Um controle real exigiria um componente autorizado no leitor, capaz de receber comandos, informar qual livro está aberto e fornecer a miniatura quando disponível. A sessão precisaria de autorização no leitor, expiração e revogação. A validação local do PIN desta demonstração não deve ser usada como autenticação de um serviço real.

O projeto é independente e não tem vínculo com a Amazon ou a Apple.
