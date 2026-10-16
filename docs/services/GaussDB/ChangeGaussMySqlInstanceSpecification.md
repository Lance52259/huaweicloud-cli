# ChangeGaussMySqlInstanceSpecification

变更数据库实例的规格。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --resize_flavor.spec_code
    required    string    body    规格码
  --is_auto_pay
    optional    string    body    变更包周期实例规格时可指定，表示是否自动从客户的账户中支付。
    
    - true，为自动支付，默认该方式。
    - false，为手动支付。
```

## 请求示例

1. 执行 `hcloud GaussDB ChangeGaussMySqlInstanceSpecification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ChangeGaussMySqlInstanceSpecification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": "value",
    "resize_flavor": {
      "spec_code": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ChangeGaussMySqlInstanceSpecification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    规格变更的任务ID，仅变更按需实例时会返回该参数
  order_id
    string    订单ID，仅变更包周期实例时会返回该参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
