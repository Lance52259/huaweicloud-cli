# ShowRegionInfo

查询云厂商支持的region

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/objectstorage/data-center`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud OMS ShowRegionInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].service_name
    string    服务名称
  [N].region_list.[N].cloud_type
    string    云服务名称
  [N].region_list.[N].value
    string    region名称
  [N].region_list.[N].description
    string    region的描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "region_list": [
      {
        "cloud_type": "AWS",
        "description": "US Standard (N. Virginia)",
        "value": "us-east-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US West (N. California)",
        "value": "us-west-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US West (Oregon)",
        "value": "us-west-2"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (Ireland)",
        "value": "eu-west-1"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (Frankfurt)",
        "value": "eu-central-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Tokyo)",
        "value": "ap-northeast-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Seoul)",
        "value": "ap-northeast-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Singapore)",
        "value": "ap-southeast-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Sydney)",
        "value": "ap-southeast-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Mumbai)",
        "value": "ap-south-1"
      },
      {
        "cloud_type": "AWS",
        "description": "South America (Sao Paulo)",
        "value": "sa-east-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US East (Ohio)",
        "value": "us-east-2"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (London)",
        "value": "eu-west-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Canada (Central)",
        "value": "ca-central-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Hong Kong)",
        "value": "ap-east-1"
      }
    ],
    "service_name": "AWS"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
