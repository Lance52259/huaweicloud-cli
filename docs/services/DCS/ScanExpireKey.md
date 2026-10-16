# ScanExpireKey

立刻扫描过期Key

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/auto-expire/scan`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DCS ScanExpireKey --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    主键ID
  instance_id
    string    实例ID
  status
    string    状态
  scan_type
    string    扫描类型
  created_at
    string    创建时间, 格式为："2020-06-15T02:21:18.669Z"
  started_at
    string    开始时间, 格式为："2020-06-15T02:21:18.669Z"
  finished_at
    string    完成时间, 格式为："2020-06-15T02:21:18.669Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-06-13T13:49:35.058Z",
  "id": "8f3620cc-65b0-43d4-9bd6-4b60a35b5559",
  "instance_id": "56776da5-761a-4c7a-8acf-6646b23a2978",
  "scan_type": "manual",
  "status": "waiting"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
