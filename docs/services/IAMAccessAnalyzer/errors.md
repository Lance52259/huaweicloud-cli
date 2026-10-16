# IAMAccessAnalyzer（IAMAccessAnalyzer）错误码

该文件为云服务 IAMAccessAnalyzer 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| AccessAnalyzer.1001 |  | 找不到ID为%s的分析器。 | 请确认分析器ID是否正确 |
| AccessAnalyzer.1002 |  | 分页标记无效。 | 请确认翻页标记是否正确 |
| AccessAnalyzer.1003 |  | 附加到资源的标签数量已超出最大限制。 | 请参考返回的error message信息检查标签数量 |
| AccessAnalyzer.1004 |  | 找不到 ID为 %s 的分析结果。 | 具体原因请联系技术支持 |
| AccessAnalyzer.1005 |  | 您操作的目标当前正在被其他请求修改，请稍后重试。 | 请稍后重试 |
| AccessAnalyzer.1006 |  | 找不到 ID 为 %s 的存档规则。 | 具体原因请联系技术支持 |
| AccessAnalyzer.1007 |  | 分析结果的筛选条件 %s 无效。 | 请输入正确的筛选条件 |
| AccessAnalyzer.1008 |  | 更新分析结果的请求无效。 | 具体原因请联系技术支持 |
| AccessAnalyzer.1009 |  | 访问被拒绝：%s。 | 具体原因请联系技术支持 |
| AccessAnalyzer.1010 |  | 资源URN无效：%s。 | 请输入正确的资源URN |
| AccessAnalyzer.1011 |  | 资源所有者的账号无效：%s。 | 请输入正确的账号 |
| AccessAnalyzer.1012 |  | 该账号创建的账号级分析器已达上限。 | 请参考返回的error message信息检查分析器的数量 |
| AccessAnalyzer.1013 |  | 请求中缺少 %s 参数。 | 请参考返回的error message信息检查请求参数 |
| AccessAnalyzer.1014 |  | 分析器的存档规则数量已超出最大限制。 | 请参考返回的error message信息检查存档规则数量 |
| AccessAnalyzer.1015 |  | 资源策略类型请求参数无效。 | 请输入正确的策略资源类型 |
| AccessAnalyzer.1016 |  | 已存在同名存档规则。 | 请参考返回的error message信息检查存档规则 |
| AccessAnalyzer.1017 |  | 附加到资源的标签的键重复。 | 请参考返回的error message信息检查资源的标签键 |
| AccessAnalyzer.1018 |  | 找不到 ID 为 %s 的预览。 | 请参考返回的error message信息检查访问预览ID |
| AccessAnalyzer.1019 |  | ID 为 %s 的预览状态不是完成。 | 请参考返回的error message信息检查访问预览ID |
| AccessAnalyzer.1020 |  | 仅支持有且仅有一种资源配置项。 | 请参考返回的error message信息检查资源配置项 |
| AccessAnalyzer.1021 |  | 目前不支持 %s 资源。 | 请参考返回的error message信息检查资源 |
| AccessAnalyzer.1022 |  | 该账号创建的组织级分析器已达上限。 | 请参考返回的error message信息检查组织分析器个数 |
| AccessAnalyzer.1023 |  | 只有组织管理员和委托管理员可以创建组织级分析器。 | 请参考返回的error message信息检查权限 |
| AccessAnalyzer.1024 |  | 分析器当前状态为 %s。 | 请参考返回的error message信息检查分析器状态 |
| AccessAnalyzer.1025 |  | %s 分析器不支持当前操作。 | 请参考返回的error message信息检查访问分析预览功能 |
| AccessAnalyzer.1026 |  | 请求中缺少 %s 参数。 | 请参考返回的error message信息检请求参数 |
| AccessAnalyzer.1027 |  | 该账号已被冻结： %s。 | 请参考返回的error message信息检查账号状态 |
| AccessAnalyzer.1028 |  | 该账号已受限： %s。 | 请参考返回的error message信息检查账号状态 |
| AccessAnalyzer.1031 |  | 检测是否有新访问权限的 %s 错误。 | 请参考返回的error message信息检查策略 |
| AccessAnalyzer.1032 |  | 不能在只有拒绝语句的策略上检查是否有新访问权限。 | 请参考返回的error message信息检查策略 |

