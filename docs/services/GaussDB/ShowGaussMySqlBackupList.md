# ShowGaussMySqlBackupList

查询全量备份列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --backup_id
    optional    string    query    备份ID。
  --backup_type
    optional    string    query    备份类型。
    
    取值范围：
    - auto：自动全量备份。
    - manual：手动全量备份。
  --begin_time
    optional    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --end_time
    optional    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --instance_id
    optional    string    query    实例ID，严格匹配UUID规则。
  --instance_name
    optional    string    query    实例名称。
  --limit
    optional    string    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    备份名称。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowGaussMySqlBackupList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlBackupList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "end_time": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowGaussMySqlBackupList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "backup_level": "2",
      "begin_time": "2020-07-08T18:41:14+0800",
      "datastore": {
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "end_time": "2020-07-08T20:45:14+0800",
      "id": "7420f28010084e838113e78f77093093br07",
      "instance_id": "3ef58db3986540d19f95151309368d34in07",
      "instance_name": "GaussDBforMySQL-gauss-e747",
      "name": "GaussDBforMySQL-gauss-e747-20200708185048266",
      "size": 2803,
      "status": "COMPLETED",
      "take_up_time": 2,
      "type": "auto"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
