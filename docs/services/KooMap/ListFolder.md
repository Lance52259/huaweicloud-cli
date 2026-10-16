# ListFolder

根据过滤条件查询当前租户的倾斜影像基本信息列表。过滤条件有：影像名称、影像别名、影像上传起止时间、影像状态、影像描述、分页偏移量、每页显示条数，影像排序规则。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/folders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    body    每页显示条数。
  --offset
    required    integer    body    偏移量，表示从第几条记录开始查询。
  --condition.folder_alias
    optional    string    body    倾斜影像别名。支持中文、英文、数字以及“_”、“-”、“.”字符，长度限制为[1, 100]。
  --condition.folder_desc
    optional    string    body    倾斜影像描述。支持中文、英文、数字以及“_”、“-”、“.”字符，长度限制为[0, 255]。
  --condition.folder_name
    optional    string    body    倾斜影像名称。支持中文、英文、数字以及“_”、“-”、“.”字符，长度限制为[1, 100]。
  --condition.from
    optional    string    body    倾斜影像上传起始时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --condition.order
    optional    string    body    倾斜影像排序规则。
    当前仅支持影像名称正序（1）、影像名称倒序（-1）、影像别名正序（2）、影像别名倒序（-2）、影像上传日期正序（3）、影像上传日期倒序（-3）。
  --condition.status
    optional    string    body    倾斜影像状态。当前仅支持处理中（0）、已完成（1）、导入失败（2）。
  --condition.to
    optional    string    body    倾斜影像上传结束时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 请求示例

1. 执行 `hcloud KooMap ListFolder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListFolder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": {
      "folder_alias": "value",
      "folder_desc": "value",
      "folder_name": "value",
      "from": "value",
      "order": "value",
      "status": "value",
      "to": "value"
    },
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud KooMap ListFolder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  folders.[N].folder_code
    string    倾斜影像的唯一标识。
  folders.[N].folder_name
    string    倾斜影像名称。
  folders.[N].folder_alias
    string    倾斜影像别名。
  folders.[N].folder_desc
    string    倾斜影像描述。
  folders.[N].obs_endpoint
    string    倾斜影像所在OBS的Endpoint。
  folders.[N].obs_path
    string    倾斜影像所在OBS的目录地址。
  folders.[N].create_time
    string    倾斜影像上传时间。
  folders.[N].status
    integer    倾斜影像状态。
    
    - 0：处理中
    - 1：已完成
    - 2：导入失败
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "folders": [
    {
      "create_time": "2023-05-11 17:10:13.000",
      "folder_alias": "xxxx",
      "folder_code": "16565875049557xxxx",
      "folder_desc": "xxxx",
      "folder_name": "xxxx",
      "obs_endpoint": "obs.xxxx.myhuaweicloud.com",
      "obs_path": "real3d/xxxxx/real-test",
      "status": 1
    },
    {
      "create_time": "2023-05-09 15:06:00.000",
      "folder_alias": "xxxx",
      "folder_code": "16558314669791xxxx",
      "folder_desc": "xxxx",
      "folder_name": "xxxx",
      "obs_endpoint": "obs.xxxx.myhuaweicloud.com",
      "obs_path": "real3d/xxxxxx/test-image-source",
      "status": 1
    }
  ],
  "page": {
    "limit": 10,
    "offset": 0,
    "total": 2
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
