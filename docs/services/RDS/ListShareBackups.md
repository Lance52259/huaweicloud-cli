# ListShareBackups

查询共享备份列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/share-backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_name
    optional    string    query    备份名称。
  --instance_id
    optional    string    query    实例ID。
  --instance_name
    optional    string    query    实例名称。
  --limit
    optional    string    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListShareBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListShareBackups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_name": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListShareBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "backup_method": "Physics,",
      "begin_time": "1671525796958,",
      "datastore": [
        {
          "type": "postgresql,",
          "version": 11.16
        }
      ],
      "end_time": "1671526030579,",
      "id": "1a46f915495347099b354ccf7324dec7br03",
      "instance_id": "d63811fb21484c76a56df05e61b12f73in03,",
      "instance_name": "xxxx.xxx,",
      "instance_status": "deleted,",
      "name": "xxxx.xxx",
      "size": "5133.503907,",
      "status": "COMPLETED,",
      "user_name": "xxxx.xxx"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
