# UpdateLtsInfoConfig

配置全量日志lts，该接口可用来开启与关闭waf全量日志以及配置日志组和日志流。日志组id和日志流id可前往云日志服务获取。配置的日志流id要属于所配置的日志组。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/config/lts/{{ltsconfig_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ltsconfig_id
    required    string    path    lts配置信息id，通过ShowLtsInfoConfig获取
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
  --enabled
    optional    boolean    body    是否开启全量日志 
     - false: 不开启 
     - true: 开启
  --ltsIdInfo.ltsAccessStreamID
    optional    string    body    访问日志流id
  --ltsIdInfo.ltsAttackStreamID
    optional    string    body    攻击日志流id
  --ltsIdInfo.ltsGroupId
    optional    string    body    日志组id
```

## 请求示例

1. 执行 `hcloud WAF UpdateLtsInfoConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateLtsInfoConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "ltsIdInfo": {
      "ltsAccessStreamID": "value",
      "ltsAttackStreamID": "value",
      "ltsGroupId": "value"
    }
  },
  "path": {
    "ltsconfig_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateLtsInfoConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    lts配置信息id
  enabled
    boolean    是否开启全量日志 
     - false: 不开启 
     - true: 开启
  ltsIdInfo.ltsGroupId
    string    日志组id
  ltsIdInfo.ltsAccessStreamID
    string    访问日志流id
  ltsIdInfo.ltsAttackStreamID
    string    攻击日志流id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "id": "c89a667487734f6a95e9967d1f373c77",
  "ltsIdInfo": {
    "ltsAccessStreamID": "4bcff74d-f649-41c8-8325-1b0a264ff683",
    "ltsAttackStreamID": "0a7ef713-cc3e-418d-abda-85df04db1a3c",
    "ltsGroupId": "f4fa07f6-277b-4e4a-a257-26508ece81e6"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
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
    "string"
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
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
