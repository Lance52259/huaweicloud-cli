# KeystoneListEndpoints

该接口可以用于查询终端节点列表。终端节点用来提供服务访问入口。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/endpoints`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --interface
    optional    string    query    终端节点平面。可能取值为：public、internal或admin。public： 用户可在公共网络接口上看到。internal：用户可在内部网络接口上看到。admin：管理员可以在安全的网络接口上看到。
  --service_id
    optional    string    query    服务ID。
```

## 请求示例

```bash
hcloud IAM KeystoneListEndpoints/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  endpoints.[N].service_id
    string    终端节点所属服务的ID。
  endpoints.[N].region_id
    string    终端节点所属区域的ID。
  endpoints.[N].links.self
    string    资源链接地址。
  endpoints.[N].links.previous
    string    前一邻接资源链接地址。
  endpoints.[N].links.next
    string    后一邻接资源链接地址。
  endpoints.[N].id
    string    终端节点ID。
  endpoints.[N].interface
    string    终端节点平面。
  endpoints.[N].region
    string    终端节点所属区域。
  endpoints.[N].url
    string    终端节点的地址。
  endpoints.[N].enabled
    boolean    终端节点是否可用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "enabled": true,
      "id": "0046cca357c94165b7a10ec2c01bdf60",
      "interface": "public",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/endpoints/0046cca357c94165b7a10ec2c01bdf60"
      },
      "region": "cn-southwest-2",
      "region_id": "cn-southwest-2",
      "service_id": "3e93d3eb20b34bfbbdcc81a79c1c3045",
      "url": "https://ims.cn-southwest-2.myhuaweicloud.com"
    },
    {
      "enabled": true,
      "id": "00d546d4823e452491407284ab26612c",
      "interface": "public",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/endpoints/00d546d4823e452491407284ab26612c"
      },
      "region": "cn-north-1",
      "region_id": "cn-north-1",
      "service_id": "5186586acd38461d84b3dbf9f02e33ae",
      "url": "https://ges.cn-north-1.myhuaweicloud.com/v1.0/$(tenant_id)s"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/endpoints"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
