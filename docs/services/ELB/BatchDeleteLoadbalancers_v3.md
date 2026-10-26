# BatchDeleteLoadbalancers

批量删除负载均衡器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_ids.[N]
    required    array<string>    body    待删除的负载均衡器id列表。
  --public_ip
    optional    boolean    body    是否删除公网IP
  --unbounded_pool
    optional    boolean    body    解绑后的游离pool是否被删除
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB BatchDeleteLoadbalancers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchDeleteLoadbalancers/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "loadbalancer_ids": [
      {}
    ],
    "public_ip": true,
    "unbounded_pool": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB BatchDeleteLoadbalancers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  job_id
    string    批量删除任务id
  loadbalancer_ids.[N]
    array<string>    待删除的负载均衡器id列表。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "6b76f5cb-cab8-48e2-919a-0ff55d230051",
  "loadbalancer_ids": [
    "5b2513ca-3290-46ad-b723-e47afb83b4d2",
    "c2d6bfd6-4eae-4995-8e5d-711fa592744c"
  ],
  "request_id": "8812a7b1-4201-45e9-8346-f12bf9a78f04"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
