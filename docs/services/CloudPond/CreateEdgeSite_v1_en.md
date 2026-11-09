# CreateEdgeSite

This API is used to register an edge site.
- An edge site is associated with a Huawei Cloud region.

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `POST /v1/{{domain_id}}/edge-sites`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --edge_site
    required    string    body    [Edge site ](tag: hws)parameters
  --edge_site.location
    required    string    body    Location information
  --edge_site.location.condition
    required    string    body    Conditions at the location.
  --edge_site.name
    required    string    body    Edge site name. The name can contain a maximum of 64 bytes. Only letters (a-z and A-Z), digits (0-9), underscores (_), and hyphens (-) are allowed.
  --edge_site.region_id
    required    string    body    Region ID of the edge site. The ID can contain a maximum of 64 bytes. Only letters (a-z and A-Z), digits (0-9), underscores (_), and hyphens (-) are allowed.
  --edge_site.description
    optional    string    body    Edge site description. The description can contain a maximum of 255 bytes and cannot contain angle brackets (<>).
  --edge_site.enterprise_project_id
    optional    string    body    Location information
  --edge_site.location.address
    optional    string    body    Province or state of the site.
  --edge_site.location.city
    optional    string    body    City or district of the location.
  --edge_site.location.condition.environment
    optional    integer    body    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  --edge_site.location.condition.installation
    optional    string    body    Rack installation.
    The value can be:
    - **UNCLEAR**: Unknown. A detailed evaluation is required.
    - **UNSUPPORT**: Rack installation is not allowed. Devices need to be installed in existing racks.
    - **SUPPORT**: Rack installation is allowed. New racks can be added to a rack group.
  --edge_site.location.condition.space
    optional    integer    body    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  --edge_site.location.condition.transport
    optional    integer    body    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  --edge_site.location.country
    optional    string    body    Country of the site (gradually taken offline and replaced by **zone_code**).
  --edge_site.location.description
    optional    string    body    Location description. The description can contain a maximum of 255 bytes and cannot contain angle brackets (<>).
  --edge_site.location.district
    optional    string    body    District or county of the location.
  --edge_site.location.name
    optional    string    body    Location name (discarded). This parameter will not be stored persistently and will not be returned for new sites.
  --edge_site.location.province
    optional    string    body    Province or state of the location.
  --edge_site.location.zone_code
    optional    string    body    Province or state of the site.
  --edge_site.project_id
    optional    string    body    ID of the project that the edge site belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond CreateEdgeSite/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond CreateEdgeSite/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "edge_site": {
      "description": "string",
      "enterprise_project_id": "string",
      "location": {
        "address": "string",
        "city": "string",
        "condition": {
          "environment": 0,
          "installation": "UNCLEAR",
          "space": 0,
          "transport": 0
        },
        "country": "CN",
        "description": "string",
        "district": "string",
        "name": "string",
        "province": "string",
        "zone_code": "string"
      },
      "name": "string",
      "project_id": "string",
      "region_id": "string"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond CreateEdgeSite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  edge_site
    string    [Edge site ](tag: hws)information
  edge_site.id
    string    Edge site ID
  edge_site.domain_id
    string    Edge site account ID
  edge_site.name
    string    Edge site name
  edge_site.description
    string    Edge site description
  edge_site.region_id
    string    Edge site region ID
  edge_site.project_id
    string    Edge site project ID
  edge_site.availability_zone_id
    string    Edge site AZ ID
  edge_site.status
    string    Edge site deployment status
  edge_site.location.name
    string    Location name (discarded). This parameter will be invalid and will not be returned for new sites.
  edge_site.location.zone_code
    string    Area where the site is located.
  edge_site.location.address
    string    Deployment location.
  edge_site.location.description
    string    Location description
  edge_site.location.country
    string    Country of the site (gradually taken offline and replaced by **zone_code**).
  edge_site.location.province
    string    Province or state of the location.
  edge_site.location.city
    string    City or district of the location.
  edge_site.location.district
    string    District or county of the location.
  edge_site.location.condition
    string    District or county of the location.
  edge_site.location.condition.environment
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_site.location.condition.space
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_site.location.condition.transport
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_site.location.condition.installation
    string    Rack installation.
    The value can be:
    - **UNCLEAR**: Unknown. A detailed evaluation is required.
    - **UNSUPPORT**: Rack installation is not allowed. Devices need to be installed in existing racks.
    - **SUPPORT**: Rack installation is allowed. New racks can be added to a rack group.
  edge_site.enterprise_project_id
    string    ID of the enterprise project that the edge site belongs to.
  edge_site.created_at
    string    Time when an edge site was created
  edge_site.updated_at
    string    Time when an edge site was updated
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "edge_site": {
    "availability_zone_id": null,
    "created_at": "2022-04-15T07:59:20.641Z",
    "description": "Location: Anhui",
    "domain_id": "2b76febbe5d34eac85d26435c1f15809",
    "id": "cc89b1e5-521d-4a85-be83-e6f7217fc63e",
    "location": {
      "address": "Location of the test site: Yaohai District in Hefei, Anhui",
      "city": "Hefei",
      "condition": {
        "environment": 0,
        "installation": "SUPPORT",
        "space": 0,
        "transport": 0
      },
      "description": "Site location",
      "district": "Yaohai",
      "province": "Anhui",
      "zone_code": "CN"
    },
    "name": "Test site",
    "project_id": "060576838600d5762f2dc000470eb164",
    "region_id": "cn-north-4",
    "status": "initial",
    "updated_at": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
