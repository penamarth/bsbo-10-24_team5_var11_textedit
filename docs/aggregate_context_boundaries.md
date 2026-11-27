# Границы агрегатов и контекстов текстового редактора

Центральный агрегат редактора — «Документ». Его корень владеет редактируемым текстом, последней сохранённой версией и привязанными к тексту диагностиками. Остальные контексты получают данные для своей задачи через `AppContext`. Например, линтер возвращает найденное слово и его позицию, а решение пользователя применить замену изменяет текст через `Document`.

```plantuml
@startuml
hide empty members
skinparam classAttributeIconSize 0

rectangle "Редактирование документа" as Editing <<Ограниченный контекст>> {
  class AppContext <<Сервис приложения>>
  class Renderer
  class FileSystemAPI
  class SyntaxHighlighter {
    +highlight(text, format)
  }
  interface Printer {
    +print(document)
  }
  rectangle "Документ" <<Агрегат>> {
    class Document <<Корень агрегата>> {
      -path
      -text
      -savedText
      +SetText(text)
      +ApplyFix(index, replacement)
      +Save(path)
      +Modified()
    }
    class Diagnostic <<Объект-значение>> {
      start, end
      word, suggestions, skipped
    }
    Document "1" *-- "0..*" Diagnostic
  }
  AppContext --> Document : текущий документ
  AppContext --> Renderer : обновляет вид
  Document --> FileSystemAPI : читает и сохраняет
  Renderer --> SyntaxHighlighter : выделяет ключевые слова
  AppContext --> Printer : передаёт на печать
}

rectangle "Проверка правописания" as Spelling <<Ограниченный контекст>> {
  interface Linter {
    +Check(text, options)
  }
  interface Suggester {
    +Suggest(word, limit)
  }
  class TextLinter
  class HunspellLinter
  class "lint.Result" as LintResult <<Объект-значение>>
  TextLinter ..|> Linter
  HunspellLinter ..|> Linter
  TextLinter ..|> Suggester
  HunspellLinter ..|> Suggester
  Linter ..> LintResult : возвращает
}

rectangle "Форматирование текста" as Formatting <<Ограниченный контекст>> {
  interface Formatter {
    +format(text)
  }
  class TextFormatter
  TextFormatter ..|> Formatter
}

rectangle "Поддержка языка Typst" as Language <<Ограниченный контекст>> {
  class TypstLSP <<Адаптер>>
  class "Вариант дополнения" as Completion <<Объект-значение>>
  TypstLSP ..> Completion : преобразует ответ сервера
}

rectangle "Предварительный просмотр Typst" as Preview <<Ограниченный контекст>> {
  class TypstCLIAdapter <<Адаптер>>
  class "Результат компиляции" as Compilation <<Объект-значение>>
  TypstCLIAdapter ..> Compilation : изображение страниц или ошибки
}

AppContext --> Linter : проверяет текст
AppContext --> Suggester : запрашивает варианты
AppContext --> Formatter : получает преобразованный текст
AppContext --> TypstLSP : синхронизирует текст и запрашивает подсказки
AppContext --> TypstCLIAdapter : запрашивает компиляцию
class "Typst Language Server" as LanguageServer <<Внешняя система>>
TypstLSP --> LanguageServer : LSP
class "Typst CLI" as Compiler <<Внешняя система>>
TypstCLIAdapter --> Compiler : вызов компилятора
@enduml
```

**Граница согласованности.** При изменении текста документ сбрасывает диагностики со старыми позициями. При выборе орфографической подсказки он проверяет диапазон замены, после чего редактор повторяет проверку. Форматирование применяется как одна правка, которую пользователь может отменить. Сохранённая версия обновляется после успешной записи файла.

**Связи контекстов.** Редактирование выступает потребителем проверки, форматирования и средств Typst. У каждого поставщика свой результат и своё правило применения.

| Поставщик | Что получает редактор | Как используется результат |
|---|---|---|
| Проверка правописания | Ошибки с диапазонами в проверенном тексте, варианты замены | `AppContext` переводит диапазоны в координаты исходного текста и передаёт диагностики документу. Замену выбирает пользователь. |
| Форматирование текста | Текст с исправленными пробелами и пунктуацией | Редактор заменяет содержимое активного документа. Запись на диск выполняется по команде сохранения. |
| Поддержка языка Typst | Сведения о конструкции в позиции курсора и варианты дополнения | Редактор показывает подсказку и вставляет выбранное дополнение в текст. Адаптер переводит запросы и ответы протокола LSP в понятия редактора. |
| Предварительный просмотр Typst | Скомпилированное представление или сообщения компилятора | Редактор обновляет область просмотра после изменений. Закрытие просмотра сохраняет исходный текст. |

Подсветка ключевых слов и печать используют содержимое текущего документа. Подсветка меняет оформление на экране, печать передаёт документ средству вывода. Обе операции сохраняют текст и признак изменений.
