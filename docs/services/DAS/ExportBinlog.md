# ExportBinlog

导出binlog解析结果到OBS桶

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --bucket_name
    required    string    body    OBS桶名称
  --task_id
    required    integer    body    binlog解析任务ID
  --info.column_list.[N].column_name
    optional    string    body    列名称
  --info.column_list.[N].column_value
    optional    string    body    列值
  --info.db_names.[N]
    optional    array<string>    body    数据库名称列表
  --info.end_time
    optional    integer    body    结束时间
  --info.file_names.[N]
    optional    array<string>    body    文件名称列表
  --info.parse_double_insert
    optional    boolean    body    是否将UPDATE语句导出为两条INSERT语句
  --info.start_time
    optional    integer    body    开始时间
  --info.tb_names.[N]
    optional    array<string>    body    表名称列表
  --info.type_list.[N]
    optional    array<string>    body    SQL类型列表（insert、update、delete、ddl）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ExportBinlog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportBinlog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "my-bucket",
    "info": {
      "column_list": [
        {
          "column_name": "string",
          "column_value": "string"
        }
      ],
      "db_names": [
        {}
      ],
      "end_time": 0,
      "file_names": [
        {}
      ],
      "parse_double_insert": true,
      "start_time": 0,
      "tb_names": [
        {}
      ],
      "type_list": [
        {}
      ]
    },
    "task_id": 1162
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ExportBinlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
