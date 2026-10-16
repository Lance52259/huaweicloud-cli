# ShowRealnameAuthenticationReviewResult

If the response to a real-name authentication application or real-name authentication change application indicates that manual review is required, this API can be used to query the review result.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/customers/realname-auths/result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --customer_id
    required    string    query    Customer account ID. You can call the API in Querying Customers to obtain the customer ID.
```

## Examples

```bash
hcloud BSSINTL ShowRealnameAuthenticationReviewResult --cli-profile=profileName --customer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  review_result
    integer    Real-name authentication review result. This parameter is returned only when the status code is 200 and the real-name authentication application has been submitted. 0: Under review1: Failed2: Approved
  opinion
    string    Review comment. This parameter is returned only when the status code is 200 and the review is not approved.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "opinion": null,
  "review_result": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
