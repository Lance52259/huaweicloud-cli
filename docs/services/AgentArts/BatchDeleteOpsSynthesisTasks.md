# BatchDeleteOpsSynthesisTasks

该接口用于通过指定任务ID列表集中清理多个评测集合成任务及其关联的历史记录。
适用场景：
- 环境清理：在完成大规模合成实验或多轮对比测试后，批量回收过期的测试任务以释放管理空间。
- 任务删除：在后台管理系统中，支持用户通过勾选方式一次性销毁多个冗余的任务条目。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets-synthesis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts BatchDeleteOpsSynthesisTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsSynthesisTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts BatchDeleteOpsSynthesisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
