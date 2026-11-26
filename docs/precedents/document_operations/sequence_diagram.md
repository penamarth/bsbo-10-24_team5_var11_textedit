# Диаграмма последовательности прецедента «Управление документами»

Актуальные вызовы из `main`, `AppContext`, `Document`, `FileSystemAPI` и `Renderer`.
Разделы с общими алгоритмами раскрывают ссылки `ref`; это не повторные действия пользователя.

[Исходник PlantUML](sequence_diagram.puml) · [Диаграмма линтинга](../../sequence_diagrams/document_linting_sequence.puml)

```plantuml
@startuml

actor "Пользователь" as User
participant "main()" as Main
participant AppContext
participant Document
participant FileSystemAPI
database "Файловая система ОС" as OS
participant Renderer

== Запуск программы (шаги 1–2) ==

User -> Main : Запустить программу
activate Main
break Передано более одного аргумента пути
    Main -> User : Подсказка в stderr; os.Exit(2)
end
Main -> Renderer : NewRenderer()
note right of Main
    main создаёт HunspellLinter и TextLinter.
    При успешной инициализации выбирает HunspellLinter,
    иначе использует TextLinter.
end note
Main -> FileSystemAPI : NewFileSystemAPI()
Main -> AppContext : NewAppContext(files, renderer, linter)
activate AppContext
AppContext -> Document : NewDocument(files)
activate Document
AppContext <-- Document : Пустой документ
deactivate Document
AppContext -> AppContext : document = новый документ; bindInput(); refresh(true)
AppContext -> Renderer : Render("", "", false, true)
activate Renderer
AppContext <-- Renderer : Отображение обновлено
deactivate Renderer
deactivate AppContext
opt Передан путь в командной строке
    Main -> AppContext : OpenInitial(path)
    AppContext -> AppContext : open(path), без guard()
    ref over AppContext, Renderer : Алгоритм open(path) из раздела открытия ниже
end
Main -> AppContext : Run()
AppContext -> Renderer : Run()
Renderer -> User : Показать текущий документ или сообщение об ошибке открытия

note over Document, Renderer
    AppContext подключает обработчики ввода в конструкторе через bindInput().
    Горячие клавиши и диалоги обрабатывает AppContext; стандартное
    редактирование текста и навигацию внутри виджетов выполняет tview.
    Renderer создаёт и отображает виджеты, передавая их события
    готовым обработчикам AppContext без выбора действий.
    AppContext хранит один текущий Document и управляет операциями.
    refresh(replace) читает Text(), Path(), Modified() текущего документа
    и вызывает Renderer.Render(text, path, modified, replace).
    Линия Document обозначает текущий или создаваемый экземпляр;
    при открытии текущий документ заменяется только после успеха.
end note

== Открытие или создание и отображение (шаги 3–6) ==

loop По команде пользователя: открыть или создать документ
    alt Открыть файл (основной сценарий)
        User -> AppContext : F3 — открыть
        AppContext -> AppContext : handleInput(event): Open()
        activate AppContext
        AppContext -> Renderer : AskPath("Открыть файл", "", accept, dismiss, input)
        activate Renderer
        deactivate Renderer
        Renderer -> User : Показать диалог ввода пути
        User -> AppContext : Ввести путь и подтвердить / отменить\n(события формы tview)
        opt Подтверждён непустой путь
            AppContext -> AppContext : accept(path): dismiss(); done(path) из Open()
            AppContext -> AppContext : guard(продолжение: open(path))
            opt guard разрешил продолжение
                AppContext -> AppContext : open(path)
                AppContext -> Document : d = NewDocument(files)
                activate Document
                AppContext <-- Document : Новый экземпляр
                deactivate Document
                AppContext -> Document : d.Open(path)
                activate Document
                Document -> Document : filepath.Abs(path)
                opt Путь успешно преобразован
                    Document -> FileSystemAPI : Read(abs)
                    activate FileSystemAPI
                    FileSystemAPI -> OS : os.ReadFile(abs)
                    FileSystemAPI <-- OS : Данные или ошибка
                    Document <-- FileSystemAPI : data, err
                    deactivate FileSystemAPI
                    opt Чтение успешно
                        Document -> Document : Проверить UTF-8; определить BOM и переводы строк\nудалить BOM, нормализовать CRLF в LF
                        opt UTF-8 корректен
                            Document -> Document : text = savedText = нормализованный текст; path = abs\nсохранить bom, newline и копию original; diagnostics = nil
                        end
                    end
                end
                AppContext <-- Document : nil или ошибка
                deactivate Document
                alt Открытие успешно
                    AppContext -> AppContext : document = d; suggCache = nil; currentError = -1
                    AppContext -> AppContext : syncDiagnostics()
                    AppContext -> Document : Diagnostics()
                    Document --> AppContext : пустая диагностика
                    AppContext -> Renderer : ShowDiagnostics(пустой []ErrorView)
                    AppContext -> AppContext : refresh(true)
                    AppContext -> Renderer : Render(text, path, modified, true)
                    activate Renderer
                    AppContext <-- Renderer : Отображение обновлено
                    deactivate Renderer
                    Renderer -> User : Показать загруженный текст и статус
                else Не удалось открыть файл (4а)
                    AppContext -> Renderer : Choose(err.Error(), ["ОК"], completeChoice(done))
                    activate Renderer
                    deactivate Renderer
                    Renderer -> User : Показать сообщение об ошибке
                    note over AppContext, Document
                        Текущий документ, диагностики и кеш не заменяются при ошибке open().
                        Если guard ранее сохранил текущий документ, это сохранение остаётся в силе.
                        Ошибка не сохраняется в AppContext.
                        Пользователь может повторить открытие.
                    end note
                end
            end
        end
        deactivate AppContext
    else Создать новый файл (3а)
        User -> AppContext : F4 — новый
        AppContext -> AppContext : handleInput(event): New()
        activate AppContext
        AppContext -> AppContext : guard(продолжение: создать документ)
        opt guard разрешил продолжение
            AppContext -> Document : NewDocument(files)
            activate Document
            AppContext <-- Document : Пустой документ без пути
            deactivate Document
            AppContext -> AppContext : document = новый документ; suggCache = nil; currentError = -1
            AppContext -> AppContext : syncDiagnostics()
            AppContext -> Document : Diagnostics()
            Document --> AppContext : пустая диагностика
            AppContext -> Renderer : ShowDiagnostics(пустой []ErrorView)
            AppContext -> AppContext : refresh(true)
            AppContext -> Renderer : Render("", "", false, true)
            activate Renderer
            AppContext <-- Renderer : Отображение обновлено
            deactivate Renderer
            Renderer -> User : Показать пустой документ
        end
        deactivate AppContext
    end
end

note over AppContext, Renderer
    guard проверяет Document.Modified(). При наличии изменений
    вызывает choose(...), затем Renderer.Choose(..., completeChoice(done)):
    «Сохранить», «Не сохранять», «Отмена».
    Обработчик done(index) продолжает операцию после успешного сохранения
    либо выбора «Не сохранять». Отмена не запускает продолжение.
    AppContext хранит dialog; dismiss() сбрасывает его и вызывает
    Renderer.dismiss() для удаления окна и возврата фокуса в редактор.
    Окно закрывается до вызова продолжения, которое может открыть следующее.
    Пустой путь оставляет форму открытой; Escape и Ctrl-C отменяют диалог.
end note

== Редактирование документа (шаги 7–9) ==

loop При каждом изменении текста пользователем
    User -> Renderer : Изменить текст через TextArea tview
    Renderer -> AppContext : textChanged() — callback TextArea
    AppContext -> AppContext : если !renderer.updating: SetText(area.GetText())
    activate AppContext
    AppContext -> Document : SetText(text)
    activate Document
    Document -> Document : text = новый текст; diagnostics = nil
    deactivate Document
    AppContext -> AppContext : suggCache = nil; currentError = -1; syncDiagnostics()
    AppContext -> Document : Diagnostics()
    Document --> AppContext : пустая диагностика
    AppContext -> Renderer : ShowDiagnostics(пустой []ErrorView)
    AppContext -> AppContext : refresh(false)
    AppContext -> Renderer : Render(text, path, modified, false)
    activate Renderer
    AppContext <-- Renderer : Отображение обновлено
    deactivate Renderer
    Renderer -> User : Отобразить текст и обновлённый статус
    deactivate AppContext
end

note over Document, Renderer
    Текст уже изменён в TextArea; Render(..., false) обновляет заголовок и статус.
    Render(..., true) также заменяет текст с флагом Renderer.updating;
    AppContext.textChanged() при этом не вызывает SetText().
    Modified() вычисляется как text != savedText. Файловой записи здесь нет.
    Линтер при ручном редактировании, открытии и создании не вызывается.
end note

== Сохранение документа (шаги 10–13) ==

loop По запросу пользователя; повтор возможен после ошибки
    alt F2 — сохранить
        User -> AppContext : handleInput(event): Save()
        AppContext -> AppContext : save(false, пустое продолжение)
    else F6 — сохранить как
        User -> AppContext : handleInput(event): SaveAs()
        AppContext -> AppContext : save(true, пустое продолжение)
    else Сохранение из guard()
        AppContext -> AppContext : save(false, продолжение открытия / создания / выхода)
    end
    activate AppContext
    AppContext -> Document : Path()
    activate Document
    AppContext <-- Document : Текущий путь или пустая строка
    deactivate Document

    opt as == true или текущий путь пуст (10а)
        AppContext -> Renderer : AskPath("Сохранить как", текущий путь, accept, dismiss, input)
        activate Renderer
        deactivate Renderer
        Renderer -> User : Предложить указать имя и расположение файла
        User -> AppContext : Ввести путь и подтвердить / отменить\n(события формы tview)
        opt Подтверждён непустой путь
            AppContext -> AppContext : accept(path): dismiss(); done(path) из save()
            AppContext -> AppContext : filepath.Abs(path)
            opt Путь успешно преобразован
                AppContext -> OS : os.Lstat(abs)
                AppContext <-- OS : Файл существует / отсутствует / ошибка
                opt Файл существует и отличается от текущего
                    AppContext -> Renderer : Choose("Заменить существующий файл?",\n["Заменить", "Отмена"], completeChoice(done))
                    activate Renderer
                    deactivate Renderer
                    Renderer -> User : Запросить подтверждение замены
                    User -> AppContext : Подтвердить / отменить (событие tview)
                    AppContext -> AppContext : completeChoice(done): dismiss(); done(index)
                end
            end
            opt Ошибка подготовки пути
                AppContext -> Renderer : Choose(err.Error(), ["ОК"], completeChoice(done))
                activate Renderer
                deactivate Renderer
                Renderer -> User : Показать ошибку; запись не выполняется
            end
        end
    end

    note over AppContext, Document
        При !as и непустом Path() запись идёт сразу в текущий путь,
        без формы, Lstat и подтверждения замены.
        В форме пустой путь оставляет диалог открытым; отмена прекращает операцию.
        Для выбранного пути: Lstat с IsNotExist разрешает создание;
        другая ошибка останавливает запись. Существующий текущий путь
        не требует подтверждения, другой существующий путь — требует.
    end note
    opt Путь готов; необходимые подтверждения получены
        AppContext -> AppContext : write(path)
        AppContext -> Document : Save(path)
        activate Document
        Document -> Document : Проверить непустой путь; filepath.Abs(path)\nвосстановить newline и BOM; при !Modified() и original != nil использовать original
        opt Подготовка успешна
            Document -> FileSystemAPI : Write(abs, data)
            activate FileSystemAPI
            ref over FileSystemAPI, OS : Алгоритм Write(abs, data) — ниже
            Document <-- FileSystemAPI : nil или ошибка
            deactivate FileSystemAPI
        end
        opt Запись завершилась успешно
            Document -> Document : Обновить path, savedText, original
        end
        AppContext <-- Document : nil или ошибка
        deactivate Document

        alt Сохранение успешно
            AppContext -> AppContext : refresh(false)
            AppContext -> Renderer : Render(text, path, false, false)
            activate Renderer
            AppContext <-- Renderer : Отображение обновлено
            deactivate Renderer
            Renderer -> User : Показать статус «Сохранён»
            AppContext -> AppContext : continuation()
        else Ошибка сохранения (12а)
            AppContext -> Renderer : Choose(err.Error(), ["ОК"], completeChoice(done))
            activate Renderer
            deactivate Renderer
            Renderer -> User : Показать сообщение об ошибке
            note over AppContext, Document
                Текст остаётся в памяти; сохранённое состояние не обновляется.
                Ошибка не хранится в AppContext; continuation() не вызывается.
                Пользователь может повторить сохранение клавишей F2.
            end note
        end
    end
    deactivate AppContext
end

== Защита несохранённых изменений: guard(continuation) ==

AppContext -> Document : Modified()
Document --> AppContext : text != savedText
alt Изменений нет
    AppContext -> AppContext : continuation()
else Есть изменения
    AppContext -> AppContext : choose(...); dialog = true
    AppContext -> Renderer : Choose("Есть несохранённые изменения.",\n["Сохранить", "Не сохранять", "Отмена"], completeChoice(done))
    User -> Renderer : Выбрать действие
    Renderer -> AppContext : completeChoice(done)(index)
    AppContext -> AppContext : dismiss(): dialog = false
    AppContext -> Renderer : dismiss()
    alt Сохранить
        AppContext -> AppContext : save(false, continuation)
        ref over AppContext, Renderer : Сохранение: continuation вызывается только после успеха
    else Не сохранять
        AppContext -> AppContext : continuation()
    else Отмена / закрытие диалога
        note over AppContext, Renderer : Продолжение не вызывается.
    end
end

== Запись файла: FileSystemAPI.Write(path, data) ==

FileSystemAPI -> FileSystemAPI : target = path; mode = 0600
FileSystemAPI -> OS : os.Stat(path)
OS --> FileSystemAPI : info, err
alt Файл существует
    FileSystemAPI -> FileSystemAPI : проверить info.Mode().IsRegular(); mode = info.Mode().Perm()
    opt Обычный файл
        FileSystemAPI -> OS : filepath.EvalSymlinks(path)
        OS --> FileSystemAPI : target, err
    end
else os.IsNotExist(err)
    note right of FileSystemAPI : Использовать исходный target и mode = 0600.
else Другая ошибка
    note right of FileSystemAPI : Вернуть ошибку без записи.
end
opt Проверки прошли, target определён
    FileSystemAPI -> OS : os.CreateTemp(filepath.Dir(target), ".textedit-*")
    OS --> FileSystemAPI : tmp, err
    opt Временный файл создан
        FileSystemAPI -> OS : tmp.Write(data) -> tmp.Chmod(mode) -> tmp.Sync() -> tmp.Close()
        OS --> FileSystemAPI : результат каждой операции
        opt Все операции успешны
            FileSystemAPI -> OS : os.Rename(tmp.Name(), target)
            OS --> FileSystemAPI : nil или ошибка
        end
        FileSystemAPI -> OS : deferred tmp.Close(); os.Remove(tmp.Name())
    end
end
note over FileSystemAPI, OS
    При первой ошибке последующие шаги записи не выполняются.
    Необычный тип файла и ошибка разрешения symlink также прекращают запись.
    Rename заменяет целевой файл; при работе через symlink заменяется его цель.
    Document обновляет сохранённое состояние только после успешного Write().
end note

== Выход из приложения ==

User -> AppContext : F10: Quit()
AppContext -> AppContext : guard(renderer.Stop)
ref over AppContext, Renderer : Защита несохранённых изменений
opt Продолжение разрешено
    AppContext -> Renderer : Stop()
    Renderer --> AppContext : Run() завершён
    AppContext --> Main : nil или ошибка Run()
    alt Ошибка Run()
        Main -> User : Сообщение в stderr; os.Exit(1)
    else Успешное завершение
        Main -> User : Завершение программы
    end
end

note over Main, Renderer
    Run() также может завершиться ошибкой независимо от Quit().
    main в этом случае печатает ошибку в stderr и завершает процесс с кодом 1.
end note

deactivate Main

@enduml
```
