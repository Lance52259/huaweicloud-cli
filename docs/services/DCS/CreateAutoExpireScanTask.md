# CreateAutoExpireScanTask

创建过期key扫描任务（Redis 3.0 不支持过期key扫描）。
过期key扫描会对键空间进行Redis的scan扫描，释放内存中已过期但是由于惰性删除机制而没有释放的内存空间。
过期key扫描在主节点上执行，会对实例性能有一定的影响，建议不要在业务高峰期进行。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS CreateAutoExpireScanTask --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    过期key扫描记录ID
  instance_id
    string    实例ID
  status
    string    扫描任务状态
  scan_type
    string    扫描方式
  created_at
    string    扫描任务创建时间,格式为："2020-06-15T02:21:18.669Z"
  started_at
    string    扫描任务开始时间,格式为："2020-06-15T02:21:18.669Z"（创建扫描任务时此值为null，不返回）
  finished_at
    string    扫描任务结束时间,格式为："2020-06-15T02:21:18.669Z"（创建扫描任务时此值为null，不返回）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-06-15T02:21:18.669Z",
  "id": "aa735b6f-3d70-44e3-9771-66c6fae7459a",
  "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
  "scan_type": "manual",
  "status": "waiting"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4818",
  "error_msg": "Do not support auto expire scan."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
