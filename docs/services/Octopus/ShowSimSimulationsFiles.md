# ShowSimSimulationsFiles

Get obs file pre-signed url in simulation.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/simulations/{{id}}/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    A unique integer value identifying this simulation.
  --type
    required    string    query    获取的文件类型
    
    * `algorithm_log` - 算法日志文件
    * `algorithm_pb` - 算法pb文件
    * `algorithm_meta` - 算法pb文件元数据
    * `sim_osi` - 仿真pb文件
    * `osi_meta` - 仿真pb文件元数据
    * `evaluation` - 评测pb文件
    * `evaluation_log` - 评测日志文件
```

## 请求示例

```bash
hcloud Octopus ShowSimSimulationsFiles --cli-profile=profileName --project_id=value --id=1 --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  algorithm_log_url
    string    算法日志下载地址
  algorithm_meta_url
    string    算法pb文件元数据下载地址
  algorithm_pb_url
    string    算法pb文件下载地址
  evaluation_log_url
    string    评测日志下载地址
  evaluation_url
    string    评测pb文件下载地址
  osi_meta_url
    string    仿真pb文件元数据下载地址
  sim_osi_url
    string    仿真pb文件下载地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm_log_url": "string",
  "algorithm_meta_url": "string",
  "algorithm_pb_url": "string",
  "evaluation_log_url": "string",
  "evaluation_url": "string",
  "osi_meta_url": "string",
  "sim_osi_url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
