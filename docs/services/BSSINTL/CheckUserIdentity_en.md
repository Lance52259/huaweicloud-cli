# CheckUserIdentity

This API is used to check whether the account name, and mobile number or email address entered by the customer can be used for registration.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/users/check-identity`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --search_type
    required    string    body    Verification type. email: indicates search by email address. mobile: indicates search by mobile number. name: indicates search by login name.
  --search_value
    required    string    body    Verification content. The value can be a mobile number, email address, or login name. The mobile number must comply with the regular expression "^\d{4}-\d+$". The value contains the country code and starts with 00. The format is "00XX-XXXXXXXX". The email address must consist of an email prefix and an email domain, as well as the (@) symbol. The value must comply with the regular expression "^([a-zA-Z-]([a-zA-Z0-9_-]){4,31})$" and contains 5 to 32 characters. The value cannot start with op_ or shadow_ and cannot contain only digits. It must start with a letter (case-insensitive) or a hyphen (-).
```

## Examples

```bash
hcloud BSSINTL CheckUserIdentity --cli-profile=profileName --search_type=value --search_value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code. For details, see Returned Values.
  error_msg
    string    Error description.
  check_result
    string    Verification result. available: The account name, mobile number, or email address is valid. used_by_user: The account name, mobile number, or email address is in use.
  mobile_remain_available_num
    integer    Number of remaining customers who can be registered using the mobile number. This field is returned only when search_type is set to mobile. It indicates that how many more customers can be registered with this mobile number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": "available",
  "error_code": "CBC.0000",
  "error_msg": "success",
  "mobile_remain_available_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
