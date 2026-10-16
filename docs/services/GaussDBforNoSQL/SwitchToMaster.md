# SwitchToMaster

该接口用于对已经搭建容灾关系的实例，将备实例升级为主实例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/switchover-master`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --force
    optional    boolean    body    是否强制备实例升主。
    若为True，则强制备实例升主，用于在主实例异常的状态下，快速恢复服务的场景：允许备实例强制升为特殊主实例，独立提供读写服务。
    默认为False，用于正常状态下备实例平缓升主。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL SwitchToMaster --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    容灾实例主备倒换的工作ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "20f793fd-2703-4339-bfb5-f1c9065b15c8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
