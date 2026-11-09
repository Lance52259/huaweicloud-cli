# ResizeEngineInstance

实例规格变更。

[**当前通过调用API，只支持按需实例进行实例规格变更。**](tag:hws,hws_hk,ctc,cmcc,hws_eu,ax)

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎的类型。支持的类型为rabbitmq。
  --instance_id
    required    string    path    实例ID。
  --oper_type
    required    string    body    变更类型。
    
    取值范围：
    
    - storage：存储空间扩容，代理数量不变。
    
    - horizontal：代理数量扩容，每个broker的存储空间不变。
    
    - vertical：垂直扩容，broker的底层虚机规格变更，代理数量和存储空间不变。
  --new_broker_num
    optional    integer    body    当oper_type参数为horizontal时，该参数有效。
  --new_product_id
    optional    string    body    规格，例如c6.8u16g.cluster，当oper_type类型是vertical时，该参数才有效且必填。
  --new_spec_code
    optional    string    body    老规格，例如dms.instance.rabbitmq.cluster.c3.8u16g，当oper_type类型horizontal时，为dms.instance.rabbitmq.cluster.c3.8u16g.5，最后的数字5为代理数
  --new_storage_space
    optional    integer    body    扩容后的存储空间。注意：磁盘容量仅支持设置为100的整数倍。
    
    当oper_type类型是storage或horizontal时，该参数有效且必填。
    
    实例存储空间 = 代理数量 * 每个broker的存储空间。
    
    - 当oper_type类型是storage时，代理数量不变，每个broker存储空间最少扩容100GB。
    
    - 当oper_type类型是horizontal时，每个broker的存储空间不变。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RabbitMQ ResizeEngineInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ ResizeEngineInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "new_broker_num": 0,
    "new_product_id": "string",
    "new_spec_code": "string",
    "new_storage_space": 0,
    "oper_type": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RabbitMQ ResizeEngineInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    规格变更任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
