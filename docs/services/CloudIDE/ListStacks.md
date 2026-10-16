# ListStacks

按region获取标签所有技术栈

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/stacks/tag`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tags
    optional    string    query    技术栈标签。默认为空值，查询全部。
    例如：Java,CPP,GO,Python;可查询多个标签
```

## 请求示例

```bash
hcloud CloudIDE ListStacks --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack.stack_list.[N].arm_config.attributes.specs.[N]
    array<string>    规格列表
  stack.stack_list.[N].arm_config.attributes.suggest
    string    提示id
  stack.stack_list.[N].arm_config.attributes.suggest_title
    string    提示信息
  stack.stack_list.[N].arm_config.attributes.volumes.[N]
    array<string>    卷容量列表
  stack.stack_list.[N].arm_config.recipe.content
    string    镜像内容
  stack.stack_list.[N].arm_config.recipe.type
    string    镜像类型
  stack.stack_list.[N].bundle_url
    string    bundleUrl
  stack.stack_list.[N].config.attributes.specs.[N]
    array<string>    规格列表
  stack.stack_list.[N].config.attributes.suggest
    string    提示id
  stack.stack_list.[N].config.attributes.suggest_title
    string    提示信息
  stack.stack_list.[N].config.attributes.volumes.[N]
    array<string>    卷容量列表
  stack.stack_list.[N].config.recipe.content
    string    镜像内容
  stack.stack_list.[N].config.recipe.type
    string    镜像类型
  stack.stack_list.[N].created_time
    string    创建时间
  stack.stack_list.[N].delete
    boolean    是否删除
  stack.stack_list.[N].description
    string    描述
  stack.stack_list.[N].disable
    boolean    是否可用
  stack.stack_list.[N].display_name
    string    显示名称
  stack.stack_list.[N].id
    integer    id
  stack.stack_list.[N].label
    string    标签
  stack.stack_list.[N].logo
    string    图标
  stack.stack_list.[N].region
    string    region
  stack.stack_list.[N].show
    boolean    是否显示
  stack.stack_list.[N].stack_name
    string    技术栈名称
  stack.stack_list.[N].tags.[N]
    array<string>    tags
  stack.stack_list.[N].updated_time
    string    修改时间
  stack.stack_list.[N].users.[N]
    array<string>    使用者
  stack.tags.[N]
    array<string>    技术栈tag集合
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stack": {
    "stack_list": [
      {
        "arm_config": {
          "attributes": {
            "specs": [
              "4U8G"
            ],
            "volumes": [
              "5GB",
              "10GB",
              "20GB"
            ]
          },
          "recipe": {
            "content": "hishell-python:x86_64_inner_latest_fuxi",
            "type": "dockerimage"
          }
        },
        "bundle_url": "https://test-static-resource.obs.cn-north-7.ulanqab.huawei.com/CloudIDEStatic/1.0.33.20211227153454/bundle.js",
        "config": {
          "attributes": {
            "specs": [
              "1U1G",
              "2U4G"
            ],
            "volumes": [
              "5GB",
              "10GB",
              "20GB"
            ]
          },
          "recipe": {
            "content": "hishell-python:x86_64_inner_latest_fuxi",
            "type": "dockerimage"
          }
        },
        "created_time": "2021-10-15 14:28:40",
        "delete": false,
        "description": "支持Python开发，集成pypi",
        "disable": false,
        "display_name": "Python",
        "id": 6,
        "region": "cn-north-7",
        "show": true,
        "stack_name": "python",
        "tags": [
          "Python"
        ],
        "updated_time": "2021-12-27 16:01:22",
        "users": [
          "ide"
        ]
      }
    ],
    "tags": [
      "Quantum",
      "Java",
      "Maven",
      "CPP",
      "JavaScript",
      "Vue",
      "ServiceComb",
      "GO",
      "Node.js",
      "Ruby",
      "Python"
    ]
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IDE.00000004",
  "error_msg": "not subscribe codeArts ide online"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
