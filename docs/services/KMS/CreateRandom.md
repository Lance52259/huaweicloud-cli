# CreateRandom

- 功能介绍：
  生成8~8192bit范围内的随机数。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/gen-random`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --random_data_length
    required    string    body    随机数的bit位长度。
    取值为8的倍数，取值范围为8~8192。
    随机数的bit位长度，取值为“512”。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS CreateRandom --cli-profile=profileName --project_id=value --random_data_length=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  random_data
    string    随机数16进制表示，两位表示1byte。随机数的长度与用户传入的参数
    “random_data_length”的长度保持一致。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "random_data": "5791C223E87120BE4B98D168F47A58BB2A88834EEADC"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
