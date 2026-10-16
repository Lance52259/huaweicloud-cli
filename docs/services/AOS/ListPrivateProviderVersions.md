# ListPrivateProviderVersions

列举私有provider版本（ListPrivateProviderVersions）

列举所选择的私有provider中所有的provider版本信息。

  * 可以使用sort_key和sort_dir两个关键字对返回结果按创建时间（create_time）进行排序。给予的sort_key和sort_dir数量须一致，否则返回400。如果未给予sort_key和sort_dir，则默认按照创建时间降序排序。
  * 如果provider_name和provider_id同时存在，则资源编排服务会检查是否两个匹配，如果不匹配则会返回400。
  * 如果provider下不存在provider版本，则返回空list。
  * 如果provider不存在则返回404。
  * 支持分页返回。如果响应中存在next_marker，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`GET /v1/private-providers/{{provider_name}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --provider_name
    required    string    path    私有provider（private-provider）的名称。此名字在domain_id+region下应唯一，可以使用小写英文、数字、中划线。仅支持以小写英文、数字开头结尾。
  --limit
    optional    integer    query    每页返回的最多结果数量
  --marker
    optional    string    query    分页标记。当一页无法返回所有结果，上一次的请求将返回next_marker以指引还有更多页数，用户可以将next_marker中的值放到此处以查询下一页的信息。此marker只能用于与上一请求指定的相同参数的请求。不指定时默认从第一页开始查询。
  --provider_id
    optional    string    query    私有provider的唯一Id，由资源编排服务随机生成，为UUID。
    
    由于私有provider名称仅仅在同一时间下唯一，即用户允许先生成一个叫helloword的私有provider，删除，再重新创建一个同名私有provider。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有provider就是我以为的那个，而不是由其他队友删除后创建的同名私有provider。
    
    因此，使用ID就可以做到强匹配。资源编排服务保证每次创建私有provider所对应的Id都不相同。
    
    如果给予的provider_id和当前私有provider的Id不一致，则返回400。
  --sort_dir
    optional    array<string>    query    指定升序还是降序
      * `asc` - 升序
      * `desc` - 降序
  --sort_key
    optional    array<string>    query    排序字段，仅支持给予create_time
```

## 请求示例

1. 执行 `hcloud AOS ListPrivateProviderVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS ListPrivateProviderVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "provider_name": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "provider_id": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

```bash
hcloud AOS ListPrivateProviderVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N]
    array<string>    私有provider版本的列表。默认以创建时间降序排序。
  page_info.next_marker
    string    向后分页标识符。如果存在，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    本页显示的条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  },
  "versions": [
    {
      "create_time": "2024-01-01T00:00:00.000Z",
      "function_graph_urn": "urn:fss:cn-north-7:b61dfe3154de4282787126568d5040f:function:default:myFG:latest",
      "provider_id": "1b15e005-bdbb-4bd7-8f9a-a09b6774b4b3",
      "provider_name": "my-hello-world-provider-name",
      "provider_version": "3.7.10",
      "version_description": "my first hello world private provider version"
    },
    {
      "create_time": "2023-01-01T00:00:00.000Z",
      "function_graph_urn": "urn:fss:cn-north-7:b61dfe3154de4282787126568d5040f:function:default:myFG:latest",
      "provider_id": "1b15e005-bdbb-4bd7-8f9a-a09b6774b4b3",
      "provider_name": "my-hello-world-provider-name",
      "provider_version": "3.7.10",
      "version_description": "my first hello world private provider version"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
