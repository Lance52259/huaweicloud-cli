# ListPublisher

查询发布商列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/publisher/query-all`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --limit
    required    string    query    大小
  --offset
    required    string    query    偏移
  --name
    optional    string    query    名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListPublisher --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPublisher --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListPublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "auth_status": "processing",
      "description": "",
      "en_name": "aaa",
      "is_delete": 0,
      "last_update_time": "2023-11-07T18:54:02.411",
      "last_update_user_id": "847a5317086c41798469d0868535943a",
      "last_update_user_name": "devcloud_devcloud_h00485561_01",
      "logo_url": "",
      "name": "aaa",
      "publisher_unique_id": "7f1c6b0f12f94b3d9e37eee0b541d3ac",
      "source_url": "",
      "support_url": "aaa@aa.com",
      "tenant_id": "ce8df55870164338a72d7e828a966a2a",
      "user_id": "847a5317086c41798469d0868535943a",
      "website": ""
    },
    {
      "auth_status": "processing",
      "description": "",
      "en_name": "dfdg",
      "is_delete": 0,
      "last_update_time": "2023-10-31T14:18:06.356",
      "last_update_user_id": "d61bdd3214a441b6ad630ce8a9c1015a",
      "last_update_user_name": "devcloud_devcloud_h00485561_01/SysReservedV3_pipel",
      "logo_url": "",
      "name": "fdfg",
      "publisher_unique_id": "4ea3d6eb6f9d40e681d7b555161dffc2",
      "source_url": "",
      "support_url": "fgddf",
      "tenant_id": "ce8df55870164338a72d7e828a966a2a",
      "user_id": "d61bdd3214a441b6ad630ce8a9c1015a",
      "website": ""
    },
    {
      "auth_status": "accept",
      "description": "字数测试",
      "en_name": "kejiyouxiangongsi",
      "is_delete": 0,
      "last_update_time": "2023-02-21T09:22:34.528",
      "last_update_user_id": "847a5317086c41798469d0868535943a",
      "last_update_user_name": "devcloud_devcloud_h00485561_01",
      "logo_url": "/api/v1/cd.png",
      "name": "杭州XXX科技有限公司",
      "publisher_unique_id": "b9fc8fb6d9194536ac66dd74c2212126",
      "source_url": "",
      "support_url": "5555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555",
      "tenant_id": "ce8df55870164338a72d7e828a966a2a",
      "user_id": "847a5317086c41798469d0868535943a",
      "website": "https://tinydesign.cloudbu.huawei.com/rp/team/ptnixbayoz"
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
