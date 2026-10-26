# BatchDeleteOpsDatasets

该接口用于通过指定评测集ID列表批量删除不再使用的评测集资源，清理以释放存储空间。
适用场景：
- 资源清理：在业务周期结束或项目归档时，批量清理过时的测试数据。
- 批量操作：支持一次性处理多个ID，适用于批量删除。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --dataset_ids.[N]
    required    array<string>    body    **参数解释：**
    待删除的评测集ID集合。
    **约束限制：**
    数组元素数量为1-1000个；单个ID长度不超过100字符。
    **取值范围：**
    由有效的评测集唯一标识符组成的列表。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts BatchDeleteOpsDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsDatasets --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataset_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts BatchDeleteOpsDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
