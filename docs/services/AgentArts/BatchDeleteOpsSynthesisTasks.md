# BatchDeleteOpsSynthesisTasks

该接口用于通过指定任务ID列表集中清理多个评测集合成任务及其关联的历史记录。
适用场景：
- 环境清理：在完成大规模合成实验或多轮对比测试后，批量回收过期的测试任务以释放管理空间。
- 任务删除：在后台管理系统中，支持用户通过勾选方式一次性销毁多个冗余的任务条目。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets-synthesis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ids.[N]
    required    array<string>    body    **参数解释：**
    单个合成任务的唯一标识符。
    **约束限制：**
    非空字符串；长度限制1-64字符。
    **取值范围：**
    标准的任务ID格式。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchDeleteOpsSynthesisTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsSynthesisTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts BatchDeleteOpsSynthesisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
