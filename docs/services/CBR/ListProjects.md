# ListProjects

查询租户的企业项目信息

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/region-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CBR ListProjects --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].domain_id
    string    域 ID
  projects.[N].is_domain
    boolean    是否是域级
  projects.[N].parent_id
    string    父项目 ID
  projects.[N].name
    string    名称
  projects.[N].description
    string    描述信息
  projects.[N].id
    string    项目ID
  projects.[N].enabled
    boolean    是否开启
  projects.[N].links.self
    string    连接地址
  links.self
    string    连接地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "self": "https://iam.cloud.com:31943/v3/auth/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "5ba348512fd541c3a57c9bb2196108f8",
      "enabled": true,
      "id": "45a3afcc926f47d08b9375694b062193",
      "is_domain": false,
      "links": {
        "self": "https://iam.cloud.com:31943/v3/projects/45a3afcc926f47d08b9375694b062193"
      },
      "name": "cn-hk1_yyx2",
      "parent_id": ""
    },
    {
      "description": "",
      "domain_id": "5ba348512fd541c3a57c9bb2196108f8",
      "enabled": true,
      "id": "438fe051ccb04aeabc0c8112a276a0dc",
      "is_domain": false,
      "links": {
        "self": "https://iam.cloud.com:31943/v3/projects/438fe051ccb04aeabc0c8112a276a0dc"
      },
      "name": "cn-xianhz-1",
      "parent_id": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
