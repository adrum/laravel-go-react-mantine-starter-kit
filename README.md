# Laravel for Go + React (Mantine) Starter Kit

## Introduction

A React starter kit for [Laravel for Go](https://laravel.com/go/docs), providing a robust, modern starting point for building Go applications with a React frontend using [Inertia](https://inertiajs.com).

Inertia allows you to build modern, single-page React applications using classic server-side routing and handlers. This lets you enjoy the frontend power of React combined with the backend productivity of Laravel for Go and lightning-fast Vite compilation.

This starter kit is built on the official [Laravel for Go application skeleton](https://github.com/laravel/go) and utilizes React 19, TypeScript, Tailwind, and the [Mantine](https://mantine.dev) component library. It includes login, registration, password reset, email verification, password confirmation, two-factor authentication, and profile, security, and appearance settings.

## Getting Started

The Laravel installer's `--using` option only supports PHP starter kits, so clone this repository instead:

```bash
git clone https://github.com/adrum/laravel-go-react-mantine-starter-kit.git example-app
cd example-app
rm -rf .git && git init

cp .env.example .env
laravel key:generate
laravel migrate

npm install
laravel dev
```

If you don't have the [Laravel CLI](https://laravel.com/go/docs/installation) installed, use `go run .` in place of `laravel` (for example, `go run . migrate`) and `npm run dev` in place of `laravel dev`.

## Documentation

Documentation for Laravel for Go can be found on the [Laravel website](https://laravel.com/go/docs). This project is not an official Laravel starter kit, but the [React starter kit documentation](https://laravel.com/docs/starter-kits) covers most of the frontend.

## Other Starter Kits

Find all my Laravel starter kits, for PHP, Go and Rust, in [adrum/laravel-starter-kits](https://github.com/adrum/laravel-starter-kits).

## License

The Laravel for Go + React (Mantine) starter kit is open-sourced software licensed under the MIT license.
