# ShowEdgeSite

This API is used to view details about an edge site.
- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:get.

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/edge-sites/{{site_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --site_id
    required    string    path    Edge site ID
```

## Examples

```bash
hcloud CloudPond ShowEdgeSite/v1 --cli-profile=profileName --domain_id=value --site_id=value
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
      "address": "Location of the edge site: Nanshan District in Shenzhen, Guangdong",
      "city": "Shenzhen",
      "condition": {
        "environment": 0,
        "installation": "SUPPORT",
        "space": 0,
        "transport": 0
      },
      "description": "Site location",
      "district": "Nanshan",
      "province": "Guangdong",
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
