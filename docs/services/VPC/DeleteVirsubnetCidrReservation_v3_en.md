# DeleteVirsubnetCidrReservation

This API is used to delete a subnet CIDR reservation that is no longer required.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/vpc/virsubnet-cidr-reservations/{{virsubnet_cidr_reservation_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virsubnet_cidr_reservation_id
    required    string    path    **Definition**:
    ID of a subnet CIDR reservation.
    **Range**:
    N/A
```

## Examples

```bash
hcloud VPC DeleteVirsubnetCidrReservation/v3 --cli-profile=profileName --project_id=value --virsubnet_cidr_reservation_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
