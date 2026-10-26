# ListHistoryDatabase

查询指定时间点可恢复的库

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/{{engine}}/instances/history/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --engine
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：postgresql,mysql
  --instance_ids.[N]
    required    array<string>    body    实例ID集合
  --restore_time
    required    integer    body    恢复时间点
  --database_name_like
    optional    string    body    数据库名，模糊查询
  --instance_name_like
    optional    string    body    实例名称，模糊查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListHistoryDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListHistoryDatabase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_name_like": "value",
    "instance_ids": [
      {}
    ],
    "instance_name_like": "value",
    "restore_time": 1
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListHistoryDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_limit": 2000,
  "instances": [
    {
      "databases": [
        {
          "name": "db1",
          "total_tables": 2
        }
      ],
      "id": "5d742eda6e574ff3a003191638ef8c51in01",
      "name": "AUTO-GENERATED-INSTANCE-57-HA-LOCALSSD",
      "total_tables": 2
    }
  ],
  "table_limit": 20000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
