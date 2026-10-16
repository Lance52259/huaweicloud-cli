# KeystoneListMappings

该接口可以用于查询映射列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/mappings`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneListMappings/v3 --cli-profile=profileName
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
  mappings.[N].id
    string    映射ID。
  mappings.[N].links.self
    string    资源链接地址。
  mappings.[N].rules.[N].local.[N].user.name
    string    联邦用户在本系统中的用户名称
  mappings.[N].rules.[N].local.[N].group.name
    string    联邦用户在本系统中所属用户组
  mappings.[N].rules.[N].remote.[N].type
    string    表示IdP断言中的属性。
  mappings.[N].rules.[N].remote.[N].any_one_of.[N]
    array<string>    输入属性值中包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  mappings.[N].rules.[N].remote.[N].not_any_of.[N]
    array<string>    输入属性值中不包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  mappings.[N].rules.[N].remote.[N].regex
    boolean    同级的any_one_of或not_any_of的值是否支持正则表达式，true：支持正则表达式，false：不支持正则表达式，默认为false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/mappings"
  },
  "mappings": [
    {
      "id": "ACME",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/mappings/ACME"
      },
      "rules": [
        {
          "local": [
            {
              "user": {
                "name": "LocalUser"
              }
            },
            {
              "group": {
                "name": "LocalGroup"
              }
            }
          ],
          "remote": [
            {
              "type": "UserName"
            },
            {
              "not_any_of": [
                "Contractor",
                "Guest"
              ],
              "type": "orgPersonType"
            }
          ]
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
