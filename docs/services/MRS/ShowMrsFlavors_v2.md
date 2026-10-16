# ShowMrsFlavors

查询MRS集群版本可用的规格

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/metadata/version/{{version_name}}/available-flavor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_name
    required    string    path    MRS集群版本，不支持多版本查询 ，例如 MRS%203.1.5.1
  --availability_zone
    optional    string    query    可用区id，用于查询指定可用区的可用规格
```

## 请求示例

```bash
hcloud MRS ShowMrsFlavors/v2 --cli-profile=profileName --project_id=value --version_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_name
    string    版本名称
  available_flavors.[N].az_code
    string    可用区code
  available_flavors.[N].az_name
    string    可用区名称
  available_flavors.[N].master.[N].flavor_name
    string    规格名称
  available_flavors.[N].core.[N].flavor_name
    string    规格名称
  available_flavors.[N].task.[N].flavor_name
    string    规格名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_flavors": [
    {
      "az_code": "az-1a",
      "az_name": "可用区1",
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
      "az_name": "可用区2",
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
      "az_name": "可用区3",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
