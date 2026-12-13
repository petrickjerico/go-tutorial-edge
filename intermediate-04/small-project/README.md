# Small Applications - Flat Structure

Every project starts out small.

```
application/
├─ main.go
├─ main_test.go
├─ utils.go
├─ utils_test.go
└─ ...
```

Start with a flat folder structure. By keeping the initial structure of your project simple, developers can focus on delivering features quick, without spending time on complex project structure. Avoid arranging and re-arranging codebase at early stages of projects, before anything of real value has been delivered. This may lead to unwanted longer feedback loops between developers and audience.

You want flat structures when building:

- Microservices - tiny applications deployed in a distributed fashion, built to do one thing, and one thing only.
- Small Tools and libraries - Command line tools or small libraries focussed on doing a handful of tasks.

Some examples to look at: [tidwall/gjson](https://github.com/tidwall/gjson), [go-yaml/yaml](https://github.com/go-yaml/yaml)
