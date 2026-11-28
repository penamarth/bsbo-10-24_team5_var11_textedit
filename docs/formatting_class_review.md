# Сверка диаграмм форматирования

Сверка выполнена с командным `develop` на `1748ab0` и новой реализацией форматирования.

- `AppContext` хранит стратегии и вызывает `Formatter.Format(*Document)`. Связь в диаграмме направлена от форматтера к документу, чей исходник он читает. [Диаграмма классов](class_diagram.svg)
- `TypstFormatter` реализует стратегию для `.typ` и адаптирует вызов внешнего процесса Typstyle. [Границы контекстов](aggregate_context_boundaries.svg)
- Диаграмма последовательности показывает действия `AppContext` на уровне сценария, как в линтинге. В общей диаграмме классов `Renderer` отвечает за терминальный интерфейс. [Диаграмма последовательности](sequence_diagrams/document_formatting_sequence.svg)

Сохранение файла через `Document` и `FileSystemAPI` остаётся отдельной операцией. [Операции с документом](precedents/document_operations/document_operations.md)
