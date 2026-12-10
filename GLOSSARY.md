# Glossary

The vocabulary this repository uses for the canonical models and the code that
stores them.

## canonical-entity

A model with its own identity (an `ID` or a natural key), such as Label or
Label Group. Its spec has a `Shape` of `canonical-entity`.

## canonical-primitive

A model that wraps a single value, such as ID, Date, or Description. It
serializes as text and converts to and from a column value.

## canonical-struct

A model with several fields but no identity of its own, such as Date Range or
Body Measurement.

## database

The package that knows a relational dialect: its SQL syntax, column types, table
definitions, and the statements that read and write each model. It works on
models and never on DTOs. It is not the package clients import.

## repository

The package clients import to store and fetch models. It assigns IDs, validates
models, runs transactions, and resolves references, calling the database package
for every statement. Each model's namespace also acts as the resolver for that
model.

A Repository exposes one accessor per model, named after the model, such as
`repo.Label().Get(ctx, id)`. The accessors are built lazily and their types are
unexported, so callers reach a model's operations only through the Repository.

Init creates the model tables when they are missing, and may be called more than
once.

A model is created or updated only through Save.

## data set

A spec-linked JSON file of starter rows for a canonical-entity, such as the
label starter set or the ISO country list. Loading one upserts each row by ID and
never deletes.

## model

The canonical Go type for a spec, with its validation. See canonical-entity,
canonical-primitive, and canonical-struct.

## DTO

The data transfer object for a model: the same shape, except every reference to
another model is held as an ID instead. DTOs are for communicating with other
systems. They are not the storage shape.
