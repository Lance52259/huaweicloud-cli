# ExecuteAction

对组件执行指定操作，如部署、升级、重启、停止、启动、伸缩、配置、回滚。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Action”，该值不可修改。
  --metadata.annotations.{*}
    optional    string    body    资源信息。
  --metadata.name
    optional    string    body    action名称。
  --spec.build.archive.artifact_namespace
    optional    string    body    产物纳管SWR组织。
  --spec.build.parameters.{*}
    optional    string    body    构建附加参数。
    - base_image：基础镜像地址。
    - build_cmd：自定义构建命令。
    - dockerfile_path：自定义dockerfile文件路径
    - dockerfile_content：自定义dockerfile内容
    - artifact_name: 针对java多模块构建，指定构建后运行的产物，以".jar"结尾。
  --spec.replica
    optional    integer    body    实例个数。
  --spec.resource_limit.cpu_limit
    optional    string    body    cpu限额。
  --spec.resource_limit.memory_limit
    optional    string    body    内存限额。
  --spec.snapshot_index
    optional    integer    body    快照序号。
  --spec.source.code.auth_name
    optional    string    body    授权名称。
  --spec.source.code.branch
    optional    string    body    分支。
  --spec.source.code.namespace
    optional    string    body    命名空间，需填写命名空间的Base64编码。
  --spec.source.sub_type
    optional    string    body    源子类型。
    - 源类型为code时，子类型表示不同的代码仓库，如DevCloud（CodeArts）、GitLab、GitHub、Gitee、Bitbucket。
    - 源类型为softwarePackage时，子类型表示不同的软件包仓库，如BinObs、BinDevCloud（CodeArts软件发布库）。
  --spec.source.type
    optional    string    body    源类型。
  --spec.source.url
    optional    string    body    url地址。
    - 源类型为image时，url地址为镜像地址。
    - 源类型为code时，url地址为git地址。
    - 源类型为softwarePackage时，url地址为软件包地址。
```

## 请求示例

1. 执行 `hcloud CAE ExecuteAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE ExecuteAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "value"
    },
    "spec": {
      "build": {
        "archive": {
          "artifact_namespace": "value"
        },
        "parameters": {
          "{*}": "value"
        }
      },
      "replica": 1,
      "resource_limit": {
        "cpu_limit": "value",
        "memory_limit": "value"
      },
      "snapshot_index": 1,
      "source": {
        "code": {
          "auth_name": "value",
          "branch": "value",
          "namespace": "value"
        },
        "sub_type": "value",
        "type": "value",
        "url": "value"
      }
    }
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE ExecuteAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"job_id\": \"xxx\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
