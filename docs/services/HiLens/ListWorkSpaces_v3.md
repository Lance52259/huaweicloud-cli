# ListWorkSpaces

查询用户名下的所有工作空间信息，并返回列表和总条目数

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --iam_user_id
    optional    string    query    用户的userId，用于查询指定的的子工作空间
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud HiLens ListWorkSpaces/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回总条目数
  workspaces.[N].workspace_id
    string    工作空间id
  workspaces.[N].ma_workspace_id
    string    对应的Modelarts工作空间的id
  workspaces.[N].project_id
    string    项目ID
  workspaces.[N].name
    string    工作空间名称
  workspaces.[N].description
    string    工作空间描述
  workspaces.[N].enterprise_project_id
    string    企业项目ID
  workspaces.[N].enterprise_project_name
    string    企业项目名称
  workspaces.[N].create_time
    integer    创建时间
  workspaces.[N].update_time
    integer    更新时间
  workspaces.[N].owner
    string    创建者
  workspaces.[N].user_id
    string    创建者的USER_ID
  workspaces.[N].used_flag
    string    正在被使用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"count\":5,\"workspaces\":[{\"workspace_id\":\"0\",\"ma_workspace_id\":null,\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"default\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1598094655508,\"update_time\":1598094655508,\"owner\":\"EI_HiLens_z00382034_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":null}]}{\"count\":30,\"workspaces\":[{\"workspace_id\":\"0\",\"ma_workspace_id\":null,\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"default\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1598094655508,\"update_time\":1598094655508,\"owner\":\"EI_HiLens_z00382034_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":null},{\"workspace_id\":\"1bfc7e9f3bca4e739c430211f5b2dca2\",\"ma_workspace_id\":\"1bfc7e9f3bca4e739c430211f5b2dca2\",\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"test_02\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1646621941032,\"update_time\":1646621941032,\"owner\":\"EI_HiLens_w00384359_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":0},{\"workspace_id\":\"7e1e13e122154f3b89092062c57f0835\",\"ma_workspace_id\":\"7e1e13e122154f3b89092062c57f0835\",\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"patrick\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1646621899989,\"update_time\":1646621899989,\"owner\":\"EI_HiLens_w00384359_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":0},{\"workspace_id\":\"f0939d40c1ac447199d0fbdaf382f3f9\",\"ma_workspace_id\":\"f0939d40c1ac447199d0fbdaf382f3f9\",\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"patrick\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1646621899980,\"update_time\":1646621899980,\"owner\":\"EI_HiLens_w00384359_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":0},{\"workspace_id\":\"1da4c70f496047228bd0fb0c84bc2a02\",\"ma_workspace_id\":\"1da4c70f496047228bd0fb0c84bc2a02\",\"project_id\":\"fff47e1722f94c4e98531bae56821372\",\"name\":\"test_01\",\"description\":null,\"enterprise_project_id\":\"0\",\"enterprise_project_name\":\"default\",\"create_time\":1646621867397,\"update_time\":1646621867397,\"owner\":\"EI_HiLens_w00384359_01\",\"user_id\":\"19a1ef99f8ed4d4ab38be5085adaf84a\",\"used_flag\":0}]}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
