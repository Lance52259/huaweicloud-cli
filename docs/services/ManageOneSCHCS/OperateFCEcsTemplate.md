# OperateFCEcsTemplate

镜像操作，包含镜像转换为弹性云服务器，弹性云服务器转换为镜像。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcecs/templates/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region
    required    string    header    区域ID。
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --is_template
    required    boolean    body    镜像操作类型(为false指镜像转为弹性云服务器，为true指弹性云服务器转为镜像)。
  --template_id
    required    string    body    镜像ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "is_template": true,
    "template_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "ac350cc7-523f-4119-8c97-b1e73fc98ee5"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
