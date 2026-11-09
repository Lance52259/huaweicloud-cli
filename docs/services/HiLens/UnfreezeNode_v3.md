# UnfreezeNode

使用运行服务费激活设备。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}/activate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud HiLens UnfreezeNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UnfreezeNode/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cpu_order_id": "string",
    "npu_gpu_order_id": "string",
    "order_id": "string"
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HiLens UnfreezeNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
