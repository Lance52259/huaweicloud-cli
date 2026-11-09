# BatchSetZonesStatus

This API is used to set the status of zones in batches.
The response contains only the zones that are updated.
Both public and private zones are supported.

- Service: DNS (DNS)
- API Version: v2
- Request: `PUT /v2.1/zones/statuses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --status
    required    string    body    **Definition**
    Status of the zone to be set
    **Constraints**
    N/A
    **Range**
    - **DISABLE**: Resolution is disabled.
    - **ENABLE**: Resolution is enabled.
    
    **Default Value**
    N/A
  --zone_ids.[N]
    required    array<string>    body    **Definition**
    ID list of zones to be set
    **Constraints**
    You can specify a maximum of 50 IDs.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchSetZonesStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchSetZonesStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": "string",
    "zone_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchSetZonesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  links.self
    string    Link to the current resource.
  zones.[N].id
    string    **Definition**
    Zone ID, which is a UUID used to identify the zone
    **Range**
    N/A
  zones.[N].name
    string    **Definition**
    Zone
    **Range**
    N/A
  zones.[N].description
    string    **Definition**
    The description of the zone.
    **Range**
    The value can contain a maximum of 255 characters.
  zones.[N].email
    string    **Definition**
    Email address of the administrator who manages the zone. The email address is used to generate the SOA record set of the zone.
    **Range**
    N/A
  zones.[N].ttl
    integer    **Definition**
    The TTL specified in the SOA record in the zone. It is measured in seconds.
    **Range**
    **1** to **2147483647**
  zones.[N].serial
    integer    **Definition**
    Sequence number used to identify zone file changes in the SOA record set of the zone. The sequence number is used for synchronization between the primary and secondary nodes.
    This parameter is reserved.
    **Range**
    N/A
  zones.[N].masters.[N]
    array<string>    **Definition**
    Primary DNS servers, from which the secondary DNS servers get DNS information
    Currently, this parameter is not used.
    **Range**
    N/A
  zones.[N].status
    string    **Definition**
    The zone status.
    **Range**
    - **ACTIVE**: The zone is normal.
    - **PENDING_CREATE**: The zone is being created.
    - **PENDING_UPDATE**: The zone is being updated.
    - **PENDING_DELETE**: The zone is being deleted.
    - **PENDING_FREEZE**: The zone is being frozen.
    - **FREEZE**: The zone is frozen.
    - **ILLEGAL**: The zone is frozen due to abuse.
    - **POLICE**: The zone is frozen due to security reasons.
    - **PENDING_DISABLE**: The zone is being disabled.
    - **DISABLE**: The zone is disabled.
    - **ERROR**: The zone failed to be created.
  zones.[N].pool_id
    string    **Definition**
    Pool ID of the zone, which is assigned by the system
    **Range**
    N/A
  zones.[N].project_id
    string    **Definition**
    Project ID of the zone
    **Range**
    N/A
  zones.[N].zone_type
    string    **Definition**
    Zone type
    **Range**
    - **public**: Public zone
    - **private**: Private zone
  zones.[N].created_at
    string    **Definition**
    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  zones.[N].updated_at
    string    **Definition**
    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  zones.[N].record_num
    integer    **Definition**
    Number of record sets for the zone
    **Range**
    N/A
  zones.[N].links.self
    string    Link to the current resource.
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "links": {
    "self": "https://Endpoint/v2.1/zones/statuses"
  },
  "metadata": {
    "total_count": 2
  },
  "zones": [
    {
      "created_at": "2016-11-17T11:56:03.439",
      "description": "This is an example zone.",
      "email": "xx@example.com",
      "id": "2c9eb155587194ec01587224c9f90149",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149"
      },
      "masters": [],
      "name": "example.com.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "DISABLE",
      "ttl": 300,
      "updated_at": "2016-11-17T11:56:05.528",
      "zone_type": "public"
    },
    {
      "created_at": "2016-11-17T12:01:17.996",
      "description": "This is an example zone.",
      "email": "xx@example.org",
      "id": "2c9eb155587228570158722996c50001",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587228570158722996c50001"
      },
      "masters": [],
      "name": "example.org.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "DISABLE",
      "ttl": 300,
      "updated_at": "2016-11-17T12:01:18.528",
      "zone_type": "public"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
