# ListAvailablePublisher

查询可用发布商

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/publisher/optional-publisher`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ListAvailablePublisher --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "auth_status": "accept",
    "description": "这里是描述",
    "en_name": "kejiyouxiangongsi",
    "is_delete": 0,
    "last_update_time": "2023-02-21T09:22:34.528",
    "last_update_user_id": "847a5317086c41798469d0868535943a",
    "last_update_user_name": "devcloud_devcloud_h00485561_01",
    "logo_url": "/api/v1/ce8df55870164338a72d7e828a966a2a/common/get-plugin-icon?object_key=default-cfb6036d13404631a04a5e7f3a5899b2-kubernetes.png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=publish",
    "name": "杭州XXX科技有限公司",
    "publisher_unique_id": "b9fc8fb6d9194536ac66dd74c2212126",
    "source_url": "",
    "support_url": "5555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555",
    "tenant_id": "ce8df55870164338a72d7e828a966a2a",
    "user_id": "847a5317086c41798469d0868535943a",
    "website": "https://tinydesign.cloudbu.huawei.com/rp/team/ptnixbayoz"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
