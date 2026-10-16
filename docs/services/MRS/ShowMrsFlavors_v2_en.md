# ShowMrsFlavors

Querying Available Specifications of an MRS Cluster Version

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/metadata/version/{{version_name}}/available-flavor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_name
    required    string    path    MRS cluster version. Multi-version query is not supported, for example, MRS 3.1.0. (If the request client does not support automatic escape, escape the space to %20, for example, MRS %203.1.0.)
  --availability_zone
    optional    string    query    AZ ID，which is used to query the available specifications of a specified AZ.
```

## Examples

```bash
hcloud MRS ShowMrsFlavors/v2 --cli-profile=profileName --project_id=value --version_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_flavors": [
    {
      "az_code": "az-1a",
      "az_name": "AZ1",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    },
    {
      "az_code": "az-1b",
      "az_name": "AZ2",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    },
    {
      "az_code": "az-1c",
      "az_name": "AZ3",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    }
  ],
  "version_name": "MRS 3.1.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
