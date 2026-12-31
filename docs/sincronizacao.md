# Sincronização e capacidade

O telefone envia uma ação numerada por vez. O Kindle mantém uma consulta HTTPS aberta enquanto detecta um livro. O servidor consulta o comando em intervalos de aproximadamente 210 ms por até nove esperas. Ao processar a ação, o Kindle envia a sequência atualizada imediatamente. O celular recebe a confirmação junto com o envio quando ela chega a tempo. Se demorar, continua consultando o estado. O botão fica desativado enquanto o comando está pendente para evitar viradas repetidas.

O aplicativo confere o foco antes de enviar uma tecla de página. O retorno da rede confirma processamento. O Folheia não captura a tela, portanto não mede o tempo de atualização do painel de tinta eletrônica. No modo automático o temporizador roda no Kindle.

## Medições da versão 0.5.2

Teste com o site publicado e um navegador Chromium em tamanho de celular. Um cliente de teste reproduziu os ciclos de consulta do Kindle com uma sessão por vez. Foram sete toques por versão. Os valores abaixo são medianas e incluem a latência de rede do ambiente de teste.

| Etapa | 0.5.1 | 0.5.2 |
| --- | ---: | ---: |
| Toque até a chegada ao leitor simulado | 1.437 ms | 474 ms |
| Toque até o botão voltar a responder | 3.457 ms | 810 ms |

Na segunda rodada, as confirmações variaram entre 271 e 1.893 ms. A região da função mudou de Washington para São Paulo. Os resultados não isolam a contribuição de cada mudança e não são garantia de latência.

## Várias pessoas

Cada sessão admite um leitor e um controle. A tentativa de entrada exige confirmação no Kindle. O PIN por si só não autoriza o telefone. O limite de criação e entrada é de 20 tentativas combinadas por minuto por endereço IP, o que pode afetar grupos na mesma rede.

O teste `node --test test/fast.test.mjs` simula 300 pares com endereços distintos e armazenamento em memória. Cada par envia um ajuste e recebe sua própria confirmação. O teste também verifica o isolamento entre as sessões, a desconexão durante a espera e o comportamento sem resposta. Ele não exerce pressão sobre o serviço público.

O serviço usa o [Runtime Cache da Vercel](https://vercel.com/docs/runtime-cache), regional e temporário. Manter 300 leitores nesse modo exige considerar centenas de requisições por segundo e milhões de leituras de cache por hora. Como referência, 300 leitores consultando um comando a cada 210 ms fariam cerca de 5,1 milhões de consultas em uma hora, sem contar autorização, estado e rede. A duração real das consultas altera esse volume. Confira as cotas do plano e monitore uso e falhas antes de ampliar o público.

Para validar 300 pares reais, use um ambiente separado, com orçamento definido. Meça a latência do percentil 95, perdas, duplicações, expirações e custo em sessões prolongadas. Para uso contínuo nessa escala, considere um serviço de mensagens com entrega por evento e armazenamento com operações atômicas para reservar PINs e confirmar sessões.

## Desenvolvimento

Execute `npm ci` e `npm test` na raiz. No diretório `native`, instale a versão de Go indicada em `go.mod` e rode `go test ./...` e `go vet ./...`. Os testes reais de rede são opcionais e ficam desligados por padrão. Para montar o ZIP, rode `python tools/package_kindle.py` na raiz com Go e Python 3.10 ou posterior. O resultado fica em `dist/`. O pacote contém um executável Linux ARMv7, o atalho, o menu, certificados públicos e licenças.
