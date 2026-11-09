# PutWarmPool

开启并修改暖池参数

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AS PutWarmPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS PutWarmPool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_init_wait_time": 0,
    "max_capacity": 0,
    "min_capacity": 0
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS PutWarmPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
