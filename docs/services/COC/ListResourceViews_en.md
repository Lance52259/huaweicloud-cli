# ListResourceViews

Query CMDB cross-account resource view.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resource/views`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    maximum number of returns.
  --marker
    optional    string    query    pagination query, pagination parameters.
```

## Examples

```bash
hcloud COC ListResourceViews --cli-profile=profileName --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    resource view id
  data.[N].name
    string    resource view name
  data.[N].manager_domain_id
    string    view creator domain id.
  data.[N].organization_id
    string    organization id.
  data.[N].organization_unit_ids.[N]
    array<string>    organization unit ids.
  data.[N].domain_ids.[N]
    array<string>    domain id list.
  data.[N].resource_types.[N]
    array<string>    resource type list
  data.[N].view_type
    string    view type
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "domain_ids": [
      "fb858e4f455646259b40065b50e72e61",
      "dc2d76541f754d68a4c8d150262d92c2",
      "08fc8d260d00d4900f0ec00c54a17060"
    ],
    "id": "67eced5bbba8867be02aeac3",
    "manager_domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "name": "qwgwegwe",
    "organization_id": "o-xuglfowux9ks92yrt7q4yc3ubsy6mjhd",
    "organization_unit_ids": [],
    "resource_types": [
      "dms.kafkas",
      "dms.queues",
      "dms.rabbitmqs",
      "dms.reliabilitys",
      "dms.kafka_nodes",
      "dms.rabbitmq_nodes",
      "dms.rocketmq_nodes",
      "dcs.redis",
      "dcs.memcached",
      "dcs.node",
      "apig.instances"
    ],
    "view_type": "organizational"
  },
  {
    "domain_ids": [
      "dc2d76541f754d68a4c8d150262d92c2",
      "08fc8d260d00d4900f0ec00c54a17060",
      "fb858e4f455646259b40065b50e72e61"
    ],
    "id": "6819f2de5219566befb2880d",
    "manager_domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "name": "rewrqw",
    "organization_id": "o-xuglfowux9ks92yrt7q4yc3ubsy6mjhd",
    "organization_unit_ids": [
      "r-mxc9k8s74gj2hu96yhn5i6kd8i9wh8k7"
    ],
    "resource_types": [
      "ecs.cloudservers",
      "bms.servers",
      "fgs.functions",
      "hcss.l-instance",
      "as.scalingGroups",
      "ims.images",
      "cph.cloudphoneservers",
      "deh.dedicatedhosts"
    ],
    "view_type": "organizational"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
