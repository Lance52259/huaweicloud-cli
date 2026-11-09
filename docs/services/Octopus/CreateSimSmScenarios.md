# CreateSimSmScenarios

创建仿真场景.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/sm/scenarios`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description.content
    required    string    body    内容
  --name
    required    string    body    名称
  --simulator
    required    string    body    仿真器名称,取值范围:A,B,C,D,E
  --version
    required    string    body    版本
  --file.filename
    optional    string    body    文件名
  --file.sha256
    optional    string    body    文件sha256值
  --gen_scenario
    optional    string    body    泛化场景
  --map
    optional    string    body    地图
  --map_filename
    optional    string    body    地图文件名
  --model
    optional    string    body    模型
  --model_filename
    optional    string    body    模型文件名
  --priority
    optional    integer    body    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  --user_id
    optional    string    body    用户id
  --user_name
    optional    string    body    用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimSmScenarios --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimSmScenarios --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": {
      "content": "string"
    },
    "file": {
      "filename": "string",
      "sha256": "string"
    },
    "gen_scenario": "string",
    "map": "string",
    "map_filename": "string",
    "model": "string",
    "model_filename": "string",
    "name": "string",
    "priority": 120,
    "simulator": "string",
    "user_id": "string",
    "user_name": "string",
    "version": "vtd"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimSmScenarios --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url
    string    地址
  id
    integer    ID
  created_at
    number    创建时间
  updated_at
    number    更新时间
  labels.[N].name
    string    标签名称
  labels.[N].url
    string    标签地址
  labels.[N].id
    integer    标签ID
  labels.[N].family
    integer    * `0` - Customized
    * `1` - Odd China
    * `2` - Open Odd
    * `3` - Odd Nhtsa
    * `4` - Open Label
  labels.[N].root
    integer    根标签
  labels.[N].tag_type
    string    标签类型
  labels.[N].parent_names.[N]
    array<string>    父标签名称
  gen_scenario
    string    泛化场景
  road_scenario
    string    路采场景
  description.content
    string    内容
  file.url
    string    地址
  file.sha256
    string    文件sha256值
  file.created_at
    number    创建时间
  file.updated_at
    number    更新时间
  file.post.url
    string    POST地址
  file.post.fields.key
    string    -
  file.post.fields.x-amz-algorithm
    string    -
  file.post.fields.x-amz-credential
    string    -
  file.post.fields.x-amz-date
    string    -
  file.post.fields.policy
    string    -
  file.post.fields.x-amz-signature
    string    -
  file.put_url
    string    PUT地址
  file.get_url
    string    GET地址
  file.expire
    integer    默认失效时间为600秒.
  file.ready
    boolean    文件状态
  file.filename
    string    文件名
  simulator
    string    仿真器名称,取值范围:A,B,C,D,E
  version
    string    版本
  map_filename
    string    地图文件名
  model_filename
    string    模型文件名
  user_id
    string    用户id
  user_name
    string    用户名
  name
    string    名称
  priority
    integer    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  map
    string    地图
  model
    string    模型
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": 0,
  "description": {
    "content": "string"
  },
  "file": {
    "created_at": 0,
    "expire": 0,
    "filename": "string",
    "get_url": "string",
    "post": {
      "fields": {
        "key": "string",
        "policy": "string",
        "x-amz-algorithm": "string",
        "x-amz-credential": "string",
        "x-amz-date": "string",
        "x-amz-signature": "string"
      },
      "url": "string"
    },
    "put_url": "string",
    "ready": true,
    "sha256": "string",
    "updated_at": 0,
    "url": "string"
  },
  "gen_scenario": "string",
  "id": 0,
  "labels": [
    {
      "family": 0,
      "id": 0,
      "name": "string",
      "parent_names": [
        "string"
      ],
      "root": 0,
      "tag_type": "string",
      "url": "string"
    }
  ],
  "map": "string",
  "map_filename": "string",
  "model": "string",
  "model_filename": "string",
  "name": "string",
  "priority": 120,
  "road_scenario": "string",
  "simulator": "string",
  "updated_at": 0,
  "url": "string",
  "user_id": "string",
  "user_name": "string",
  "version": "vtd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
