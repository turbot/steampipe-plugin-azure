---
title: "Steampipe Table: azure_relay_namespace - Query Azure Relay Namespaces using SQL"
description: "Allows users to query Azure Relay namespaces, including their SKU, status, minimum TLS version, public network access and private endpoint connections."
folder: "Relay"
---

# Table: azure_relay_namespace - Query Azure Relay Namespaces using SQL

Azure Relay lets services in a private network be reached from the cloud without opening firewall ports, through hybrid connections and WCF relays. A Relay namespace is the container for them and holds the network and TLS settings they share.

## Table Usage Guide

The `azure_relay_namespace` table lists the Relay namespaces in a subscription. Use it to audit which namespaces are reachable from public networks, which still accept TLS versions below 1.3, and which have private endpoints.

## Examples

### Basic info
List each namespace with its SKU, status and region.

```sql+postgres
select
  name,
  resource_group,
  region,
  sku_name,
  status,
  created_at
from
  azure_relay_namespace;
```

```sql+sqlite
select
  name,
  resource_group,
  region,
  sku_name,
  status,
  created_at
from
  azure_relay_namespace;
```

### List namespaces whose minimum TLS version is below 1.3
Relay accepts a minimum TLS version of 1.2 or 1.3. Hybrid post-quantum key exchange needs TLS 1.3.

```sql+postgres
select
  name,
  resource_group,
  region,
  minimum_tls_version
from
  azure_relay_namespace
where
  minimum_tls_version is distinct from '1.3';
```

```sql+sqlite
select
  name,
  resource_group,
  region,
  minimum_tls_version
from
  azure_relay_namespace
where
  minimum_tls_version is not '1.3';
```

### List namespaces that allow public network access
Find namespaces reachable from any network rather than only through private endpoints or IP rules.

```sql+postgres
select
  name,
  resource_group,
  public_network_access
from
  azure_relay_namespace
where
  public_network_access = 'Enabled';
```

```sql+sqlite
select
  name,
  resource_group,
  public_network_access
from
  azure_relay_namespace
where
  public_network_access = 'Enabled';
```

### Get private endpoint connection details for each namespace
List each private endpoint connection and whether it is approved.

```sql+postgres
select
  name,
  c ->> 'id' as connection_id,
  c -> 'properties' -> 'privateLinkServiceConnectionState' ->> 'status' as connection_status
from
  azure_relay_namespace,
  jsonb_array_elements(private_endpoint_connections) as c;
```

```sql+sqlite
select
  name,
  json_extract(c.value, '$.id') as connection_id,
  json_extract(c.value, '$.properties.privateLinkServiceConnectionState.status') as connection_status
from
  azure_relay_namespace,
  json_each(private_endpoint_connections) as c;
```
