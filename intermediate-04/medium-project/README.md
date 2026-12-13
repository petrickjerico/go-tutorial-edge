# Medium/Large Sized Applications - Modularization

As projects mature and start to outgrow the flat structure, it is worthwhile to consider modularizing the codebase.

```
rest-api/
├─ main.go
├─ user/
│  ├─ user.go
│  ├─ login.go
│  └─ registration.go
├─ articles/
│  └─ articles.go
├─ utils/
│  └─ common_utils.go
└─ ...
```

A website REST API, for example, might have endpoints that handle user registration and login, and another group which handle a users’ content in a CRUD-like fashion. In this case, the application can be segregated into semantic groups of functionalitym potentially centralizing core logics shared across common components into a shared package.

Some examples to look at:

- [google/go-cloud](https://github.com/google/go-cloud): broken up the project into packages for each of the IAAS Cloud Providers, each package containing all of the code pertinent to that specific cloud provider.
- [ipfs/go-ipfs](https://github.com/ipfs/go-ipfs): peer-to-peer filesystem written in Go based off of previous systems such as Git and BitTorrent.
- [hashicorp/consul](https://github.com/hashicorp/consul)
- [gohugoio/hugo](https://github.com/gohugoio/hugo)

When projects start to feel bloated, consider further splitting the codebase into multiple projects instead.
