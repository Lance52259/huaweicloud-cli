# ListEnvs

本接口用于获取租户在工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）的运行服务清单。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/envs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --env_types
    optional    string    query    云服务类型
    - STUDIO：设计态服务。
    - CLOUD_BASIC：公有云基础版数据建模引擎。
    - CLOUD_TRIAL：公有云体验版数据建模引擎。
    - EDGE_BASIC：边缘云基础版数据建模引擎。
    - CLOUD_LINKX：公有云基础版数字主线引擎。
    - EDGE_LINKX：边缘云基础版数字主线引擎。
  --page_num
    optional    integer    query    页码
  --page_size
    optional    integer    query    当前页大小
```

## 请求示例

```bash
hcloud iDME ListEnvs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_num
    integer    分页查询的页数。
  page_size
    integer    分页查询时，每页最多展示的记录数。
  total_size
    integer    总共条数。
  total_pages
    integer    总共页数。
  result.[N].project_id
    string    项目ID。
  result.[N].region_id
    string    区域ID。
  result.[N].env_id
    string    运行服务的ID。
  result.[N].env_name
    string    运行服务的名称。
  result.[N].env_status
    string    运行服务的状态。
  result.[N].env_app_link_status
    string    运行服务与应用间的状态。
  result.[N].env_app_link_status_msg
    string    运行服务与应用间的状态信息。
  result.[N].endpoint
    string    访问方式。
  result.[N].job_id
    string    创建运行服务的jobId。
  result.[N].env_conf_info
    string    运行服务的配置信息。
  result.[N].app_id
    string    部署的应用ID。
  result.[N].app_version
    string    部署的应用版本。
  result.[N].app_name_en
    string    部署应用的英文名称。
  result.[N].app_name_cn
    string    部署应用的中文名称。
  result.[N].enabled
    boolean    应用是否可用。
    - 0：被认为是false。
    - 非0：被认为是true。
  result.[N].expire_time
    integer    运行服务的过期时间。
  result.[N].last_deploy_time
    integer    最后部署时间。
  result.[N].deploy_user_id
    string    上次部署应用的IAM用户ID。
  result.[N].charging_mode
    string    计费模式。
  result.[N].create_time
    integer    运行服务的创建时间。
  result.[N].resource_id
    string    绑定主资源ID。
  result.[N].deployable
    boolean    是否支持部署。
  result.[N].uninstallable
    boolean    是否支持卸载。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_num": null,
  "page_size": null,
  "result": [
    {
      "app_id": null,
      "app_name_cn": null,
      "app_name_en": null,
      "app_version": null,
      "charging_mode": "",
      "create_time": null,
      "deploy_user_id": null,
      "deployable": "",
      "enabled": "",
      "endpoint": null,
      "env_app_link_id": null,
      "env_app_link_status": null,
      "env_app_link_status_msg": null,
      "env_conf_info": "",
      "env_id": "",
      "env_name": "",
      "env_status": "",
      "expire_time": null,
      "job_id": null,
      "last_deploy_time": null,
      "project_id": "",
      "region_id": "",
      "resource_id": "",
      "uninstallable": ""
    }
  ],
  "total_pages": null,
  "total_size": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
