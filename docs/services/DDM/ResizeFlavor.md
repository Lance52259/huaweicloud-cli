# ResizeFlavor

变更DDM实例规格。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/flavor`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --spec_code
    required    string    body    变更至新规格的资源规格编码。
  --group_id
    optional    string    body    实例默认一个组，此时不需要传入该参数。当使用组功能创建多个组时, 需要传入需要规格变更的对应组的group_id。
  --is_auto_pay
    optional    boolean    body    变更包年包月实例规格时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。true，表示自动从账户中支付。false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ResizeFlavor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ResizeFlavor --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_id": "3e5a9063d3b84729b0a3310fad3a0942gr09",
    "is_auto_pay": false,
    "spec_code": "ddm.c6s.4xlarge.2"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    规格变更的任务id，仅变更按需实例时会返回该参数。
  order_id
    string    订单id，仅变更包周期实例时会返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "2x414788a5112333a02390e2eb0ea227"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
