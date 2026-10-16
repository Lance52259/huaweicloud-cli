# ListNodeEncryptdatas

获取边缘节点绑定的加密数据

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edm/nodes/{{node_id}}/encryptdatas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --node_id
    required    string    path    边缘节点ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud IEF ListNodeEncryptdatas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListNodeEncryptdatas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IEF ListNodeEncryptdatas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  encrypt_datas.[N].id
    string    加密数据ID
  encrypt_datas.[N].name
    string    加密数据名称
  encrypt_datas.[N].description
    string    加密数据描述
  encrypt_datas.[N].config.[N].name
    string    加密数据项键名，小写英文字母、数字、中划线，以小写字母或数字开头，最大长度为32个字符，不能为空
  encrypt_datas.[N].config.[N].value
    string    加密数据项键值
  encrypt_datas.[N].config.[N].is_encrypted
    boolean    加密数据项键值是否已加密，默认为true
  encrypt_datas.[N].project_id
    string    项目ID
  encrypt_datas.[N].ief_instance_id
    string    铂金版实例ID，专业版实例为default
  encrypt_datas.[N].domain_id
    string    租户账户ID
  encrypt_datas.[N].created_time
    integer    加密数据创建时间
  encrypt_datas.[N].updated_time
    integer    加密数据更新时间
  count
    integer    加密数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "encrypt_datas": [
    {
      "config": [
        {
          "is_encrypted": true,
          "name": "test",
          "value": "00000001000000014CD5110B4B0220A0922E657EB1AAEEDED416C1ACA452898BD9E49A369D815AE1"
        },
        {
          "is_encrypted": true,
          "name": "ttt",
          "value": "00000001000000019899554D877CF33E335EA4BF9677EA16CF7FF8ACBF4662DBAE8B59DEB45B9E9F"
        }
      ],
      "created_time": 1636102579,
      "description": "jiasd",
      "domain_id": "d0857ebddc514a7381c3673363e61337",
      "id": "bda00470-6276-45e7-a31c-d8df49aaddb0",
      "ief_instance_id": "default",
      "name": "edm",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "updated_time": 1636103433
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
