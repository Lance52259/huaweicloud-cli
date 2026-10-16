# KeystoneCreateGroup

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)创建用户组。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group.name
    required    string    body    用户组名，长度小于等于128字符。
  --group.description
    optional    string    body    用户组描述信息，长度小于等于255字节。
  --group.domain_id
    optional    string    body    用户组所属账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneCreateGroup/v3 --cli-profile=profileName --group.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  group.description
    string    用户组描述信息。
  group.id
    string    用户组ID。
  group.domain_id
    string    用户组所属账号ID。
  group.name
    string    用户组名称。
  group.links.self
    string    资源链接地址。
  group.create_time
    integer    用户组创建时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "group": {
    "create_time": 1578969208707,
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "id": "077a4c7bcd8010d53fb7c003e9d966c2",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/groups/077a4c7bcd8010d53fb7c003e9d966c2"
    },
    "name": "IAMGroup"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
