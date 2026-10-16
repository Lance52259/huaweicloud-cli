# ListInferApiKeys

本接口用于查询当前系统中的apikey列表，适用于管理员或用户需要查看和管理apikey的场景。调用此接口前，确保已具备相应的查询权限。返回的列表将包含每个apikey的基本信息，如apikey值、创建时间、绑定的服务等。如果当前系统中没有apikey，将返回空列表或相应的异常信息，提示用户检查查询条件。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/api-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    optional    string    query    **参数解释：**
    apikey_id，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的apikey，其中key_id字段即为apikey_id。
    **约束限制：**
    不涉及。
    **取值范围：**
    apikey_id只能由英文小写字母、数字组成，且长度为32个字符。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --name
    optional    string    query    **参数解释：**
    apikey_name，通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的apikey，其中name字段即为apikey_name。
    **约束限制：**
    不涉及。
    **取值范围：**
    apikey_name。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    分页列表查询的偏移量。
    **约束限制：**
    offset必须是limit的整数倍。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --scope
    optional    string    query    **参数解释：**
    生效范围，枚举值，可选值为USER、SERVICE。
    **约束限制：**
    不涉及。
    **取值范围：**
    - USER：表示生效范围为用户级别，可以访问该用户创建的所有在线服务。
    - SERVICE：表示生效范围为单个服务，可以访问绑定该api-key的在线服务。
    **默认取值：**
    不涉及。
  --service_id
    optional    string    query    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --service_name
    optional    string    query    **参数解释：**
    服务名，用户在[创建服务](CreateInferService.xml)时自定义。
    **约束限制：**
    服务名称不能重复。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
    **默认取值：**
    不涉及。
  --with_user_scope
    optional    boolean    query    **参数解释：**
    是否查询鉴权范围为USER类型的API KEY，当同时指定service_id时可查询该服务所有可访问的API KEY。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    false。
  --workspace_id
    optional    string    query    **参数解释：**
    工作空间ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferApiKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferApiKeys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "key_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "scope": "value",
    "service_id": "value",
    "service_name": "value",
    "with_user_scope": true,
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListInferApiKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].key_id
    string    **参数解释：**
    api-key的ID，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的api-key，其中id字段即为api-key的ID。
    **取值范围：**
    UUID格式。
  data.[N].name
    string    **参数解释：**
    api-key的名称，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-64个字符，可以包含字母、汉字、数字、连字符和下划线。
  data.[N].description
    string    **参数解释：**
    api-key的描述，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-256个字符，可以包含字母、汉字、数字、连字符和下划线。
  data.[N].create_time
    string    **参数解释：**
    api-key的创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字，如1609459200000。
  data.[N].scope
    string    **参数解释：**
    api-key生效范围。
    **取值范围：**
    - USER：表示生效范围为用户级别，可以访问该用户创建的所有在线服务。
    - SERVICE：表示生效范围为单个服务，可以访问绑定该api-key的在线服务。
  data.[N].domain_id
    string    **参数解释：**
    用户domain ID。获取方法请参见[获取账号名和账号ID](modelarts_03_0148.xml)。
    **取值范围：**
    账号ID。
  data.[N].project_id
    string    **参数解释：**
    [用户项目ID](tag:hws,hws_hk,fcs,fcs_super)[资源空间ID](tag:hcs,hcs_sm)。获取方法请参见[[获取项目ID和名称](tag:hws,hws_hk,fcs,fcs_super)[获取资源空间ID和名称](tag:hcs,hcs_sm)](modelarts_03_0147.xml)。
    **取值范围：**
    账号的项目ID。
  data.[N].services.[N].id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    服务ID。
  data.[N].services.[N].name
    string    **参数解释：**
    服务名。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
  data.[N].workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    工作空间ID。
  current
    integer    **参数解释：**
    当前页码，从0开始计数
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数，根据传入的limit字段和数据总条数计算得出。如总记录条数为10，limit（单页最大条目数）为3，则页数为4
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页数量
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录条数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "create_time": 1743494875405,
      "description": "test",
      "domain_id": "04f258c83e00d5****example",
      "key_id": "8a0e847095f063aa0****example",
      "name": "api-keys-name-test",
      "project_id": "04f258c84780d5a52f3****example",
      "scope": "SERVICE",
      "services": []
    },
    {
      "create_time": 1743228962325,
      "description": "test",
      "domain_id": "04f258c83e00d5a50f38c****example",
      "key_id": "8a0e4a2d95e088ea0195e0****example",
      "name": "test",
      "project_id": "04f258c84780d5a52f3bc****example",
      "scope": "SERVICE",
      "services": []
    },
    {
      "create_time": 1743228957659,
      "description": "test",
      "domain_id": "04f258c83e00d5a****example",
      "key_id": "8a0e4a2d95e088ea01****example",
      "name": "test123123",
      "project_id": "04f258c84780d5a****example",
      "scope": "SERVICE",
      "services": []
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
