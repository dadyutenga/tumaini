# Documentation

## Operating the system

| Document | About |
| --- | --- |
| [deployment.md](deployment.md) | branches, releases, pipeline, server setup |
| [backup-and-dr.md](backup-and-dr.md) | backups, restore and recovery |

## Developing

| Document | About |
| --- | --- |
| [api/openapi.yaml](api/openapi.yaml) | the API, generated from `api/base.yaml` and `api/fragments/` |
| [spec/API reference.md](<spec/API reference.md>) | route list, checked against the code by a test |
| [../backend/database/README.md](../backend/database/README.md) | database schema and migrations |
| [../backend/database/DATA_DICTIONARY.md](../backend/database/DATA_DICTIONARY.md) | tables, columns and constraints |
| [database/database-transition.md](database/database-transition.md) | history and decisions behind the current schema |
| [swahili-glossary.md](swahili-glossary.md) | Swahili terms used in the interface |
| [identity-and-access.md](identity-and-access.md) | accounts, employees, the Admin grant, Shop and Services |

## Original specification

These predate the change to one business per installation and describe some features since removed. Where they differ from the code and migrations, the code is right.

- [SRS](spec/SRS.md)
- [Backend design](<spec/Backend design.md>)
- [Frontend design](<spec/Frontend design.md>)
- [Database schema](<spec/Database schema.md>)
- [Website design and screens](<spec/Website Design and Screen Specification.md>)
