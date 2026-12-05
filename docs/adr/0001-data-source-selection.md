# 0001 - Data source selection

Date: 2026/12/5

## Status

Accepted

## Context

As metaget is not an official product, we don't have access to Riot Games' official API to collect ranked solo queue data that satisfies metaget's requirements (GM+ only, large sample size), so it was necessary to evaluate and choose an external source to get useful data.

Two websites were considered as good options (none of them have a public API so web-scraping would be necessary no matter the source)

1. deeplol.gg: Had every filter needed for the project, but its sample size was too low
2. lolalytics.com: The choice for the project, matched the requirements (GM+ filter, separated region metrics and other useful stats). Its website says that LoLalytics is the only website that includes every individual game.

## Decision

We decided to go on with the project using LoLalytics as the data source for high-level ranked solo queue statistics.

## Consequences

#### Advantages: 
- High quality and very large sample data
- Matched every necessity metaget needs

#### Disadvantages:
- The website is structured on TailwindCSS selectors, that makes it more difficult to guarantee the ingestion if a big layout update were to be implemented on it.