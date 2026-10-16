# ListDataServiceMarketApis

查询服务目录API列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/market`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --asc_or_desc
    optional    string    body    升序、降序。
  --auth_type
    optional    string    body    认证类型。
  --is_authorized
    optional    boolean    body    是否显示已被授权。
  --is_hot_recently
    optional    boolean    body    是否显示热销状态。
  --is_owner
    optional    boolean    body    是否显示拥有者。
  --is_release_recently
    optional    boolean    body    是否显示最近发布。
  --is_update_recently
    optional    boolean    body    是否显示最近更新。
  --limit
    optional    integer    body    查询条数。
  --market_sort_type
    optional    string    body    排序参数。
  --offset
    optional    integer    body    查询起始坐标。
  --success_and_failure_rate
    optional    boolean    body    是否显示7天内成功率与失败率。
  --visibility
    optional    string    body    API可见性，WORKSPACE：工作空间可见，PROJECT： 项目可见，DOMAIN：租户可见，SPECIFIC_PROJECT：指定项目可见。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDataServiceMarketApis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDataServiceMarketApis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asc_or_desc": "value",
    "auth_type": "value",
    "is_authorized": true,
    "is_hot_recently": true,
    "is_owner": true,
    "is_release_recently": true,
    "is_update_recently": true,
    "limit": 1,
    "market_sort_type": "value",
    "offset": 1,
    "success_and_failure_rate": true,
    "visibility": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDataServiceMarketApis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    API总条数。
  apis.[N].id
    string    API ID。
  apis.[N].name
    string    API名称。
  apis.[N].auth_type
    string    认证类型。
  apis.[N].application_num
    integer    授权使用的应用数量。
  apis.[N].call_num
    integer    被调用量。
  apis.[N].user_name
    string    创建者。
  apis.[N].create_time
    integer    创建时间。
  apis.[N].update_time
    integer    更新时间。
  apis.[N].is_owner
    boolean    是否当前空间的API。
  apis.[N].is_authorized
    boolean    是否已被授权。
  apis.[N].is_update_recently
    boolean    是否最近更新（三天内更新过该API）。
  apis.[N].is_release_recently
    boolean    是否新品上市（三天内新发布的API）。
  apis.[N].is_hot_recently
    boolean    是否热销产品（三天内有其他空间用户申请该API）。
  apis.[N].success_rate
    string    7天内调用成功率。
  apis.[N].failure_rate
    string    7天内调用失败率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "application_num": 0,
      "auth_type": "NONE",
      "call_num": 1,
      "create_time": 1704420144000,
      "failure_rate": null,
      "id": "bb110fcffb5f319eb08939e877566d6a",
      "is_authorized": null,
      "is_hot_recently": null,
      "is_owner": null,
      "is_release_recently": null,
      "is_update_recently": null,
      "name": "bug_dws",
      "success_rate": null,
      "update_time": 1704532548000,
      "user_name": "ei_dayu_y00321344_01"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
