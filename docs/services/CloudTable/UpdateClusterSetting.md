# UpdateClusterSetting

修改集群配置

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言类型
  --cluster_id
    required    string    path    集群ID
  --hbase_modify_settings.[N].new_value
    required    string    body    设置的参数值
  --hbase_modify_settings.[N].parm_name
    required    string    body    待修改的参数名
  --is_reboot
    required    string    body    是否重启
  --hbase_modify_settings.[N].id
    optional    string    body    参数ID，可不传
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudTable UpdateClusterSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudTable UpdateClusterSetting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hbase_modify_settings": [
      {
        "id": "string",
        "new_value": "string",
        "parm_name": "string"
      }
    ],
    "is_reboot": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudTable UpdateClusterSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  modify_result
    boolean    配置修改结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"modify_result\": true,\n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CloudTable.0140",
  "error_msg": "Invalid parameter project id or cluster id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
