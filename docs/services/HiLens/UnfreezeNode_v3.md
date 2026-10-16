# UnfreezeNode

使用运行服务费激活设备。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}/activate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
  --cpu_order_id
    optional    string    body    订单ID，大型设备使用CPU时激活的订单
  --npu_gpu_order_id
    optional    string    body    订单ID，大型设备使用GPU/NPU时激活的订单
  --order_id
    optional    string    body    订单ID，小型轻型设备激活时使用的订单
```

## 请求示例

1. 执行 `hcloud HiLens UnfreezeNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UnfreezeNode/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cpu_order_id": "value",
    "npu_gpu_order_id": "value",
    "order_id": "value"
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud HiLens UnfreezeNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_id
    string    设备ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
