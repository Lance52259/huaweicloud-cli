# ListAgreements

Querying for List of Agreements

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/agreement`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain_id
  --agreement_id.[N]
    optional    array<string>    query    Agreement id
  --agreement_status.[N]
    optional    array<string>    query    agreement status
  --agreement_type.[N]
    optional    array<string>    query    Agreement type
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --offset
    optional    integer    query    Specifies the pagination offset.
  --page_reverse
    optional    boolean    query    Specifies the pagination parameter.
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key.[N]
    optional    array<string>    query    sorted by Keys:
    - agreement_id: Agreement ID
    - agreement_type: Agreement type
    - agreement_status: Agreement status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListAgreements --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListAgreements --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "agreement_id.[N]": [
      "value1"
    ],
    "agreement_status.[N]": [
      "value1"
    ],
    "agreement_type.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListAgreements --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agreements
    array    -
  agreements.agreement_id
    string    Specifies the agreement ID.
  agreements.agreement_status
    string    -
  agreements.agreement_type
    string    -
  agreements.domain_id
    string    domain id
  agreements.signed_time
    string    Specifies the time when the agreement is signed.
  agreements.url
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agreements": [
    {
      "agreement_id": "string",
      "agreement_status": "SIGNED",
      "agreement_type": "DC_OUT_TRAFFIC_FEE_CONFIRM",
      "domain_id": "string",
      "signed_time": "string",
      "url": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
