# KeystoneListGroups

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询用户组列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    用户组所属账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --name
    optional    string    query    用户组名，长度小于等于128字符，获取方式请参见：[获取用户组名](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneListGroups/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].description
    string    用户组描述信息。
  groups.[N].id
    string    用户组ID。
  groups.[N].domain_id
    string    用户组所属账号ID。
  groups.[N].name
    string    用户组名称。
  groups.[N].links.self
    string    资源链接地址。
  groups.[N].links.previous
    string    前一邻接资源链接地址。
  groups.[N].links.next
    string    后一邻接资源链接地址。
  groups.[N].create_time
    integer    用户组创建时间。
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "create_time": 1536293929624,
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "5b050baea9db472c88cbae67e8d69726",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/groups/5b050baea9db472c88cbae67e8d69726"
      },
      "name": "IAMGroupA"
    },
    {
      "create_time": 1578107542861,
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "07609e7eb200250a3f7dc003cb7a4e2d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/groups/07609e7eb200250a3f7dc003cb7a4e2d"
      },
      "name": "IAMGroupB"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/groups"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
