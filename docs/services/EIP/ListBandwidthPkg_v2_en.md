# ListBandwidthPkg

Queries the bandwidth add-on package list.

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v2/{{project_id}}/bandwidthpkgs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned items on each pageValue range: 0 to [2000]. 2000 is the difference item of the site. The specific value is determined by the site.
  --marker
    optional    string    query    ID of the resource at the start of the page query. If the value is empty, the resource at the first page is queried
  --offset
    optional    integer    query    Start resource sequence number of the page-based query
```

## Examples

```bash
hcloud EIP ListBandwidthPkg/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidthpkgs.[N].resourceId
    string    - Function Description: Refueling package ID.
    - Value range: 1 to 64, including digits, letters, underscores (_), and hyphens (-).
  bandwidthpkgs.[N].resourceName
    string    - Function Description: Refueling package name.
  bandwidthpkgs.[N].processedTime
    string    - Function Description: resource creation time, in UTC format: 2016-03-28T00:00:00Z.
  bandwidthpkgs.[N].bandwidthId
    string    - Function Description: ID of the original bandwidth bound to the add-on package.
  bandwidthpkgs.[N].pkgSize
    integer    - Function Description: size of the add-on packet, that is, the increased bandwidth over the original bandwidth.
    - Value range: > 1 MB, pkgSize + Original bandwidth < Bandwidth upper limit specified by the cloud service bandwidth interface.
  bandwidthpkgs.[N].tenantId
    string    - Function Description : DOMAIN ID
  bandwidthpkgs.[N].billingInfo
    string    - Function Description: information about an add-on package order. If this parameter is not empty, the value is orderId:productId.
  bandwidthpkgs.[N].startTime
    string    - Function Description: Indicates the start time when an add-on package takes effect. The UTC time format is 2016-03-28T00:00:00Z.
    - Value range: startTime >= time when the service processes the request.
  bandwidthpkgs.[N].endTime
    string    - Function Description: UTC time format: 2016-03-28T00:00:00Z
    - Value range: startTime < endTime
  bandwidthpkgs.[N].status
    string    - Function Description: indicates the resource status of an add-on package. Only the administrator can change the resource status.
    - Value range: ''pending'', ''active'', ''completed'', ''error''
  bandwidthpkgs_links.[N].href
    string    - links
  bandwidthpkgs_links.[N].rel
    string    - Page turning flag
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidthpkgs": [
    {
      "bandwidthId": "6c50f312-2eab-4f08-9da2-b41b0801d8be",
      "billingInfo": "CS1810091953KI13V:edcb94a885a84ed3a3fdf8ea4d2741da",
      "endTime": "2018-10-28 21:2:17.465126",
      "pkgSize": "5",
      "processTime": "2018-10-13 20:21:17.465126",
      "resourceID": "0003cb59-eaa4-4c05-85bd-4b4cc806992c",
      "resourceName": "bandwidthpkg-test",
      "startTime": "2018-10-24 21:2:17.465126",
      "status": "pending",
      "tenantId": "e136ddf186a84dff9c5d5364de79f4e4"
    }
  ],
  "bandwidthpkgs_links": [
    {
      "href": "https://vpc.br-iaas-odin1.ulanqab.huawei.com:443/v2/0605767f6f00d5762ff9c001c70e7359/bandwidthpkgs?limit=2000\u0026marker=4fc74637-753f-46cb-af8c-b58528887a79\u0026page_reverse=true",
      "rel": "previous"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
