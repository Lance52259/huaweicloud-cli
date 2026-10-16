# ListResourceInstances

查询资源实例。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型。
    
    - cph-server，云手机服务器
    [- elastic-cloud-phone, 弹性云手机实例](tag:hws_test)
  --action
    required    string    body    操作标识（仅限于filter，count）：filter（过滤），count(查询总条数)。 为filter时表示分页查询，为count只需按照条件将总条数返回即可。
  --limit
    optional    string    body    查询记录数。
    
    action为count时无此参数。
    
    action为filter时，默认为1000。limit最多为1000，不能为负数，最小值为1。
  --matches.[N].key
    optional    string    body    键。
    
    当前key的参数值只能取“resource_name”，此时value的参数值为资源名称。
  --matches.[N].value
    optional    string    body    值。
    
    当前key的参数值只能取“resource_name”，此时value的参数值为资源名称。
  --offset
    optional    string    body    索引位置， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。
    
    action为count时无此参数。
    
    action为filter时，默认为0，必须为数字，且不能为负数。
  --tags.[N].key
    optional    string    body    键。
    
    - 最大长度127个unicode字符。
    
    - key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    - 最多10个value。
    
    - value不允许重复。
    
    - 每个值最大长度255个unicode字符。
    
    - 如果values为空则表示any_value。
    
    - value之间为或的关系。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源。
```

## 请求示例

1. 执行 `hcloud CPH ListResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CPH ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_detail
    string    资源详情。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].tags.[N].key
    string    键。
    
    - 最大长度127个unicode字符。         
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，不能以_sys_开头。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
  resources.[N].tags.[N].value
    string    值列表。
    
    - 每个值最大长度255个unicode字符。
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，但首尾不能含有空格。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
  total_count
    integer    资源总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resource1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
