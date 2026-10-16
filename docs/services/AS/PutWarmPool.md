# PutWarmPool

开启并修改暖池参数

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID
  --instance_init_wait_time
    optional    integer    body    实例初始化等待时间，单位：秒
  --max_capacity
    optional    integer    body    暖池最大容量，暖池最小与最大容量必须同时填写或不填写。暖池最小容量和最大容量填写时必须相等
  --min_capacity
    optional    integer    body    暖池最小容量，暖池最小与最大容量必须同时填写或不填写。暖池最小容量和最大容量填写时必须相等
```

## 请求示例

1. 执行 `hcloud AS PutWarmPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS PutWarmPool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_init_wait_time": 1,
    "max_capacity": 1,
    "min_capacity": 1
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS PutWarmPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
