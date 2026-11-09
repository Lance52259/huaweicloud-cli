# ListAgreements

This API is used to query an agreement.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/agreement`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain_id
  --agreement_id
    optional    array    query    Agreement ID.
  --agreement_status
    optional    array    query    Agreement status.
  --agreement_type
    optional    array    query    Agreement type.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --page_reverse
    optional    boolean    query    Whether to reverse pages.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListAgreements/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListAgreements/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "agreement_id": [
      "value1"
    ],
    "agreement_status": [
      "value1"
    ],
    "agreement_type": [
      "value1"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "page_reverse": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListAgreements/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  agreements.[N].domain_id
    string    domain id
  agreements.[N].agreement_id
    string    Specifies the agreement ID.
  agreements.[N].agreement_type
    string    Specifies the agreement type.
    
    **DC_OUT_TRAFFIC_FEE_CONFIRM**: outbound traffic billing notification
  agreements.[N].agreement_status
    string    Specifies the agreement status.
    
    - **SIGNED**: The agreement has been signed.
    - **UNSIGNED**: The agreement has not been signed.
    - **NOT_READY**: The agreement has not been released.
  agreements.[N].url
    string    Specifies the agreement URL.
  agreements.[N].signed_time
    string    Specifies the time when the agreement is signed.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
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
  ],
  "page_info": {
    "current_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
