# BatchDeleteOpsDatasets

该接口用于通过指定评测集ID列表批量删除不再使用的评测集资源，清理以释放存储空间。
适用场景：
- 资源清理：在业务周期结束或项目归档时，批量清理过时的测试数据。
- 批量操作：支持一次性处理多个ID，适用于批量删除。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud AgentArts BatchDeleteOpsDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsDatasets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataset_ids": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts BatchDeleteOpsDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
