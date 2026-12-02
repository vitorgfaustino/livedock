# ADR 0001 — Persistência local do LiveDock APP Standalone

**Estado:** aprovado com ressalvas na Fase 02A e integrado em `develop` pelo
PR #6 (`0ba83af`). A decisão permanece em vigor na Fase 02B, sem migração de
esquema.

## Problema

O protótipo guarda a última URL e a preferência TCP, além dos registros
criptográficos da Fase 01C. Câmeras, origens e painéis passam a ter vida
própria. O cadastro precisa ser consistente após falhas de escrita e funcionar
em Android API 31 com o mesmo motor de reprodução e sem conta ou servidor.

## Alternativas

| Alternativa | Benefícios | Desvantagens | Dependências | Decisão |
|---|---|---|---|---|
| SQLite + `SQLiteOpenHelper` | Transações, FKs, índices e consultas nativos. API disponível no Android de referência. Esquema relacional aproveitável para validar futuras configurações gerenciadas. | SQL, conversão de linhas e migrações mantidos no projeto. Comportamento real exige instrumentação. | Nenhuma nova em produção. | Adotada para o catálogo. |
| AndroidX Room | Validação de consultas em compilação, DAOs e suporte a testes de migração. Usa integridade e transações SQLite. | Runtime e geração de código aumentam o grafo, o tempo de build e tendem a aumentar o tamanho. O custo líquido neste APK não foi medido. | Room e processamento de código. | Reavaliar quando o número de consultas e migrações justificar. |
| Arquivos locais estruturados | Portabilidade de formato e implementação inicial pequena para um único documento. | Relações, atualização parcial, controle concorrente, validação e migrações teriam de ser implementados. Reescritas de snapshots ampliam custo de I/O conforme o cadastro cresce. | Nenhuma se usado o Android/Java padrão. | Reservados para formatos futuros de intercâmbio, após especificação. |
| SharedPreferences | Disponível na plataforma e suficiente para preferências simples. | Sem FKs, consultas relacionais ou transação com o banco. O mapa cresce com o catálogo e exige validação própria. | Nenhuma. | Preservada para as preferências e registros existentes da reprodução do protótipo. |

## Decisão e consequências

Quatro tabelas e um repositório interno cobrem os relacionamentos atuais, com
abertura sob demanda e operações síncronas destinadas a uma thread de trabalho.
SQLite grava metadados, endpoint cifrado e credencial cifrada na mesma
transação. O Android Keystore conserva a chave dedicada ao catálogo. O formato
criptográfico AES-256-GCM e a geração de chave são compartilhados com a Fase
01C, com outra AAD e outro alias para impedir cruzamento de registros.

O tamanho real é medido no release-test. A plataforma fornece o SQLite e o
Keystore, com variações de versão entre dispositivos. A instrumentação cobre
o Android de referência. Tempo de abertura, I/O e memória ainda carecem de
medições quando houver um fluxo de cadastro e volumes representativos.

O custo de manutenção passa a incluir migrações explícitas e testes de esquema.
Revisar a decisão se novas migrações tornarem a manutenção manual onerosa,
se consultas gerenciadas exigirem outras garantias ou se medições apontarem
contenção/I/O relevante no hardware de referência. Perda da chave exige
recuperação explícita dos registros afetados.

- [SQLiteOpenHelper na documentação Android](https://developer.android.com/reference/android/database/sqlite/SQLiteOpenHelper)
- [AndroidX Room](https://developer.android.com/training/data-storage/room)
- [Android Keystore](https://developer.android.com/privacy-and-security/keystore)
