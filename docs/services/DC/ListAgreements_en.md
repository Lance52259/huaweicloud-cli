# ListAgreements

Querying for List of Agreements

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/agreement`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DC ListAgreements --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListAgreements --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DC ListAgreements --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
