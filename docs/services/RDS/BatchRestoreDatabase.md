# BatchRestoreDatabase

库级时间点恢复

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/batch/restore/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instances.[N].databases.[N].new_name
    required    string    body    恢复后库名
  --instances.[N].databases.[N].old_name
    required    string    body    恢复前库名
  --instances.[N].instance_id
    required    string    body    实例ID
  --instances.[N].restore_time
    required    integer    body    恢复时间
  --instances.[N].is_fast_restore
    optional    boolean    body    是否使用极速恢复，可先根据”获取实例是否能使用极速恢复“接口判断本次恢复是否能使用极速恢复。
    如果实例使用了XA事务，采用极速恢复的方式会导致恢复失败！
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS BatchRestoreDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchRestoreDatabase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instances": [
      {
        "databases": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ],
        "instance_id": "value",
        "is_fast_restore": true,
        "restore_time": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS BatchRestoreDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restore_result": [
    {
      "instance_id": "5d742eda6e574ff3a003191638ef8c51in01",
      "job_id": "749d6254-f4f0-4f72-aa32-876e220d2496"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
