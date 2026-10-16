# KeystoneUpdateMapping

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)更新映射。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH /v3/OS-FEDERATION/mappings/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    待更新的映射ID。
  --mapping.rules.[N].remote.[N].type
    required    string    body    表示IdP断言中的属性。
  --mapping.rules.[N].local.[N].group.name
    optional    string    body    联邦用户在本系统中所属用户组
  --mapping.rules.[N].local.[N].user.name
    optional    string    body    联邦用户在本系统中的用户名称
  --mapping.rules.[N].remote.[N].any_one_of.[N]
    optional    array<string>    body    输入属性值中包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  --mapping.rules.[N].remote.[N].not_any_of.[N]
    optional    array<string>    body    输入属性值中不包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  --mapping.rules.[N].remote.[N].regex
    optional    boolean    body    同级的any_one_of或not_any_of的值是否支持正则表达式，true：支持正则表达式，false：不支持正则表达式，默认为false。
```

## 请求示例

1. 执行 `hcloud IAM KeystoneUpdateMapping/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneUpdateMapping/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "mapping": {
      "rules": [
        {
          "local": [
            {
              "group": {
                "name": "value"
              },
              "user": {
                "name": "value"
              }
            }
          ],
          "remote": [
            {
              "any_one_of": [
                {}
              ],
              "not_any_of": [
                {}
              ],
              "regex": true,
              "type": "value"
            }
          ]
        }
      ]
    }
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud IAM KeystoneUpdateMapping/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mapping.id
    string    映射ID。
  mapping.links.self
    string    资源链接地址。
  mapping.rules.[N].local.[N].user.name
    string    联邦用户在本系统中的用户名称
  mapping.rules.[N].local.[N].group.name
    string    联邦用户在本系统中所属用户组
  mapping.rules.[N].remote.[N].type
    string    表示IdP断言中的属性。
  mapping.rules.[N].remote.[N].any_one_of.[N]
    array<string>    输入属性值中包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  mapping.rules.[N].remote.[N].not_any_of.[N]
    array<string>    输入属性值中不包含指定值才生效，并返回布尔值，返回值不能用于local块中的占位符。在同一个remote数组元素中，any_one_of与not_any_of互斥，两者至多填写一个，不能同时填写。
  mapping.rules.[N].remote.[N].regex
    boolean    同级的any_one_of或not_any_of的值是否支持正则表达式，true：支持正则表达式，false：不支持正则表达式，默认为false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "mapping": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
