# RunCreateInstance

创建实例，实例中会生成图片索引库，用来存放图片特征。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model
    required    string    body    模型名称，支持如下模型名称：
    
    - common-search，通用图片搜索，适用于图片库中搜索相似内容或类别的图片。
    
    - image-recommend，版权图片推荐，适用于版权摄影图片库中查找并推荐相同或相似版权图片。
    
    - image-copyright，图片版权，适用于从海量图片库中快速识别侵权盗用图片。
  --name
    required    string    body    实例名称。
    
    - 仅支持小写字母（a-z）、数字，横杠和下划线。
    
    - 以字母开头，长度在16位以内。
  --description
    optional    string    body    描述。
  --level
    optional    integer    body    规格，即实例的图片数量规格。默认为30000000（单位：张），当前仅支持默认规格。
  --tags.[N]
    optional    array<string>    body    图片自定义标签，每个实例最多支持10个标签，自定义标签不支持英文字母大写。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunCreateInstance/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunCreateInstance/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "level": 1,
    "model": "value",
    "name": "value",
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ImageSearch RunCreateInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    模型展示名或领域名称。
  desc
    string    描述。
  registerDate
    integer    注册时间。
  expiredDate
    integer    过期时间，-1表示永不过期。
  level
    integer    规格，即实例的图片数量规格，默认为30000000（单位：张）。
  tags.[N]
    array<string>    图片自定义标签。
  status
    string    实例的状态，有以下状态信息：
      - NORMAL：正常。
      - ARREARAGE：欠费。
      - CREATION：创建中。
      - CREATION_FAILD：创建失败。
      - DELETING：删除中。
      - DELETING_FAILED：删除失败。
      - ABNORMAL：异常。
  instanceName
    string    实例名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desc": "register service for user model test.",
  "domain": "model description",
  "expiredDate": -1,
  "instanceName": "test_instance ",
  "level": 30000000,
  "registerDate": 1528203334203,
  "status": "NORMAL",
  "tags": [
    "tag1",
    "tag2"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.3000",
  "error_msg": "TInstance name is already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
