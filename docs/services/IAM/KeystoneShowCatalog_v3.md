# KeystoneShowCatalog

该接口可以用于查询请求头中X-Auth-Token对应的服务目录。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/auth/catalog`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneShowCatalog/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalog.[N].endpoints.[N].id
    string    终端节点ID。
  catalog.[N].endpoints.[N].interface
    string    终端节点平面，public表示为公开。
  catalog.[N].endpoints.[N].region
    string    终端节点所属区域。
  catalog.[N].endpoints.[N].region_id
    string    终端节点所属区域的ID。
  catalog.[N].endpoints.[N].url
    string    终端节点的地址。
  catalog.[N].id
    string    服务ID。
  catalog.[N].name
    string    服务名。
  catalog.[N].type
    string    服务类型。
  links.self
    string    资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog": [
    {
      "endpoints": [
        {
          "id": "33e1cbdd86d34e89a63cf8ad16a5f49f",
          "interface": "public",
          "region": "*",
          "region_id": "*",
          "url": "https://iam.myhuaweicloud.com/v3.0"
        }
      ],
      "id": "100a6a3477f1495286579b819d399e36",
      "name": "iam",
      "type": "iam"
    },
    {
      "endpoints": [
        {
          "id": "6c91faa9890f40b397542561e3d87444",
          "interface": "public",
          "region": "*",
          "region_id": "*",
          "url": "https://cbc.ap-southeast-1.myhuaweicloud.com/v1.0"
        }
      ],
      "id": "ad7396ee0eea4281a180c4230641b72f",
      "name": "bss-intlv1",
      "type": "bss-intlv1"
    }
  ],
  "links": {
    "self": "https://iam.myhuaweicloud.com/v3/auth/catalog"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
