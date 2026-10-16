# VPCEP（VPCEP）错误码

该文件为云服务 VPCEP 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| EndPoint.0002 |  | 参数异常。 | 校验参数是否正确。 |
| EndPoint.0006 |  | 无效的数量限制。 | 请输入正确的limit参数。 |
| EndPoint.0007 |  | 无效的操作。 | 请输入正确的action参数。 |
| EndPoint.0009 |  | 访问远端地址不匹配。 | 请确认是否有权访问。 |
| EndPoint.0010 |  | 无效的分页。 | 请输入正确的offset参数。 |
| EndPoint.0014 |  | project_id无效。 | 请输入正确的project_id。 |
| EndPoint.0015 |  | 规格无效。 | 请输入正确的规格。 |
| EndPoint.0016 |  | 批量操作资源数量超过限制。 | 请缩小您批量操作资源的数量。 |
| EndPoint.0017 |  | sort_key无效。 | 请输入正确的sort_key。 |
| EndPoint.0018 |  | sort_dir无效。 | 请输入正确的sort_dir。 |
| EndPoint.0019 |  | 状态无效。 | 请输入正确的status。 |
| EndPoint.0020 |  | vpcId无效。 | 请输入正确的vpcId。 |
| EndPoint.0021 |  | marker_id无效。 | 请输入正确的marker ID。 |
| EndPoint.0022 |  | 请求次数太多，请稍后重试。 | 请稍后重试。 |
| EndPoint.0023 |  | 无效的subnet_id。 | 请输入正确的subnet_id。 |
| EndPoint.1003 |  | 服务名称无效。 | 请输入正确的服务名称。 |
| EndPoint.1004 |  | 创建终端节点请求无效。 | 请输入正确的请求体。 |
| EndPoint.1008 |  | 获取token失败。 | 请联系技术支持。 |
| Endpoint.1018 |  | 申请资源数量超出配额。 | 请联系技术支持。 |
| EndPoint.1019 |  | 无效的routetable ID。 | 请输入正确的routetable ID参数。 |
| EndPoint.2001 |  | 当前用户下不存在该VPC。 | 请输入正确的当前用户下的VPC ID。 |
| EndPoint.2002 |  | 请求入参为空。 | 参数不能不空，请输入正确的参数。 |
| EndPoint.2003 |  | 终端节点服务不存在。 | 请输入终端节点服务。 |
| EndPoint.2004 |  | 终端节点服务不可用。 | 请稍后重试，如若不行请联系技术支持。 |
| EndPoint.2009 |  | 规格不存在。 | 请输入正确规格。 |
| EndPoint.2011 |  | 输入参数VPC ID为空。
 | 请输入有效的参数VPC ID。 |
| EndPoint.2012 |  | 您没有权限连接该终端节点服务。 | 请确认是否有权访问。 |
| EndPoint.2013 |  | 终端节点不属于终端节点服务。 | 请确认终端节点是否正确。 |
| EndPoint.2014 |  | 终端节点已连接终端节点服务。 | 已经连接，无需再次连接。 |
| EndPoint.2015 |  | 终端节点被冻结。 | 请确认冻结原因，联系技术支持。 |
| EndPoint.2016 |  | 终端节点pool IP不存在。 | 请联系技术支持。 |
| EndPoint.2017 |  | 终端节点ID无效。 | 请输入正确的Endpoint ID。 |
| EndPoint.2018 |  | 终端节点正在删除中。 | 请选择可用的终端节点。 |
| EndPoint.2019 |  | 终端节点正在创建中。 | 终端节点正在创建中。 |
| EndPoint.2020 |  | 查询qrMac或sgMac不存在。 | 请联系技术支持。 |
| EndPoint.2021 |  | 查询VPC失败。 | 请联系技术支持。 |
| EndPoint.2022 |  | 终端节点创建失败。 | 请联系技术支持。 |
| EndPoint.2023 |  | 终端节点未获取cidr。 | 请联系技术支持。 |
| EndPoint.2024 |  | shadowVpc或shadowPort为空。 | 请联系技术支持。 |
| EndPoint.2025 |  | 终端节点端口不存在。 | 请联系技术支持。 |
| EndPoint.2026 |  | VNI为空。 | 请联系技术支持。 |
| EndPoint.2027 |  | 操作类型不存在。 | 请输入有效的操作类型。 |
| EndPoint.2028 |  | 终端节点服务端口或协议为空。 | 请输入有效的终端节点服务端口或协议。 |
| EndPoint.2029 |  | 被请求的终端节点服务ID为空。 | 请输入有效的终端节点服务ID。 |
| EndPoint.2031 |  | 当前只支持单个业务。 | 接受/拒绝终端节点服务的连接只支持单个业务。 |
| EndPoint.2033 |  | 输入参数enable_dns无效。 | 请输入有效的enable_dns。 |
| EndPoint.2034 |  | 输入参数enable_dns错误。 | 请输入正确的enable_dns。 |
| EndPoint.2035 |  | 系统参数dns.enable无效。 | 请联系技术支持。 |
| EndPoint.2037 |  | 当前Network不属于该VPC。 | 请核对参数是否正确。 |
| EndPoint.2038 |  | 资源池不存在。 | 请联系技术支持。 |
| EndPoint.2039 |  | 路由表已被终端节点使用。 | 请联系技术支持。 |
| EndPoint.2040 |  | 当前终端节点未绑定路由表。 | 请联系技术支持。 |
| EndPoint.3001 |  | 创建端口失败。 | 请联系技术支持。 |
| EndPoint.3002 |  | 权限无效。 | 请联系技术支持。 |
| EndPoint.3003 |  | 端口ID无效。 | 请联系技术支持。 |
| EndPoint.3004 |  | 无效的port。 | 请联系技术支持。 |
| EndPoint.3005 |  | 无法删除终端节点服务。 | 请联系技术支持 |
| EndPoint.3006 |  | 终端节点服务被终端节点使用。 | 请联系技术支持。 |
| EndPoint.3008 |  | 端口不存在。 | 请联系技术支持。 |
| EndPoint.3009 |  | cidr无效。 | 请联系技术支持。 |
| EndPoint.3010 |  | IP无效。 | 请输入正确的IP。 |
| EndPoint.3011 |  | 在创建interface类型终端节点服务时，不需要参数IP。 | 请输入正确的请求体。 |
| EndPoint.3013 |  | vlan类型的终端节点服务请求不能包含vpcId。 | 请输入正确的请求体。 |
| EndPoint.3014 |  | interface类型终端节点服务请求不能包含cidr | 请输入正确的请求体。 |
| EndPoint.3015 |  | vlan类型的终端节点服务请求不能包含portId。 | 请输入正确的请求体。 |
| EndPoint.3016 |  | vlan类型的终端节点服务请求不能包含ip。 | 请输入正确的请求体。 |
| EndPoint.3017 |  | 无效的CIDRs。 | 请输入正确的CIDRs参数。 |
| EndPoint.3018 |  | vlan类型的终端节点服务请求不能包含vpcId。 | 请输入正确的请求体。 |
| EndPoint.3021 |  | serverType参数无效。 | 请输入有效的serverType。 |
| EndPoint.3022 |  | 创建网络失败。 | 请联系技术支持。 |
| EndPoint.3023 |  | 创建子网失败。 | 请联系技术支持。 |
| EndPoint.3035 |  | 终端节点服务授权操作错误。 | 请输入正确的授权操作。 |
| EndPoint.3036 |  | 权限列表不能为空。 | 请输入正确的请求体。 |
| EndPoint.3040 |  | 添加回滚任务失败。 | 请联系技术支持。 |
| EndPoint.3042 |  | 端口ID不属于当前VPC。 | 请输入正确的请求体。 |
| EndPoint.3043 |  | 服务端口无效。 | 请输入正确的请求体。 |
| EndPoint.3044 |  | Ports与已有endpoint service的Ports冲突。 | 请输入正确的请求体。 |
| EndPoint.3045 |  | 终端节点服务目前的状态不支持修改其他属性。 | 请输入正确的请求体。 |
| EndPoint.3046 |  | IP和已有的终端节点服务冲突。 | IP和已有的终端节点服务冲突。 |
| EndPoint.3048 |  | netType无效。 | 请输入有效的netType |
| EndPoint.3049 |  | 终端节点服务白名单记录总量超过限制。 | 删除无效白名单或将白名单权限设置为*。 |
| EndPoint.3051 |  | vip port id无效。 | 请输入正确的vip port id。 |
| EndPoint.3052 |  | portId和ip不能同时修改。 | 请输入正确的请求体。 |
| EndPoint.3053 |  | vipPortId和ip不能同时修改。 | 请输入正确的请求体。 |
| EndPoint.3054 |  | 不能修改portId或vipPortId。 | 请输入正确的请求体。 |
| EndPoint.3055 |  | 不能修改ip。 | 请输入正确的请求体。 |
| EndPoint.3056 |  | 单个后端资源支持的终端节点服务数量超过限制。 | 请联系技术支持。 |
| EndPoint.3057 |  | 不能修改cidr。 | 请输入正确的请求体。 |
| EndPoint.3058 |  | dns name不合法。 | 请输入正确的dns name参数。 |
| EndPoint.3059 |  | dns name已经存在。 | 请联系技术支持。 |
| EndPoint.3060 |  | 没有权限添加dns name。 | 请联系技术支持。 |
| EndPoint.3061 |  | dns name个数超过限制。 | 请联系技术支持。 |
| EndPoint.3062 |  | 终端节点服务ID无效。 | 请输入正确的endpoint_service_id参数。 |
| EndPoint.3063 |  | 端口ID无效。 | 请输入正确的端口ID。 |
| EndPoint.3066 |  | 标签不能为空。 | 请输入正确的请求体。 |
| EndPoint.3067 |  | 标签键不能重复。 | 请输入正确的请求体。 |
| EndPoint.3068 |  | 标签键和值必须符合规范。 | 请输入正确的请求体。 |
| EndPoint.3069 |  | 标签总数超出限制。 | 请联系技术支持。 |
| EndPoint.3070 |  | 资源类型错误。 | 请联系技术支持。 |
| EndPoint.3071 |  | 标签值不能重复。 | 请联系技术支持。 |
| EndPoint.3072 |  | 标签键长度不符合规范。 | 请输入规范的标签键。 |
| EndPoint.3073 |  | 标签值长度不符合规范。 | 请输入规范的标签值。 |
| EndPoint.3074 |  | 端口映射个数超出限制。 | 请联系技术支持。 |
| EndPoint.3075 |  | 协议无效。 | 请联系技术支持。 |
| EndPoint.3076 |  | service name是非法的。 | 请输入合法的service name。 |
| EndPoint.4001 |  | 查询子网失败。 | 请联系技术支持。 |
| EndPoint.4002 |  | 创建子网失败。 | 请联系技术支持。 |
| EndPoint.4003 |  | 删除子网失败。 | 请联系技术支持。 |
| EndPoint.4005 |  | 查询netWork失败。 | 请联系技术支持。 |
| EndPoint.4006 |  | 创建netWork失败。 | 请联系技术支持。 |
| EndPoint.4007 |  | 删除netWork失败。 | 请联系技术支持。 |
| EndPoint.4009 |  | 查询端口失败。 | 请联系技术支持。 |
| EndPoint.4010 |  | 创建端口失败。 | 请联系技术支持。 |
| EndPoint.4011 |  | 删除端口失败。 | 请联系技术支持。 |
| EndPoint.4013 |  | 查询代理失败。 | 请联系技术支持。 |
| EndPoint.4014 |  | 查询路由失败。 | 请联系技术支持。 |
| EndPoint.4015 |  | 未找到路由。 | 请联系技术支持。 |
| EndPoint.4016 |  | 添加interface路由失败 | 请联系技术支持。 |
| EndPoint.4017 |  | 删除interface路由失败。 | 请联系技术支持。 |
| EndPoint.4018 |  | 添加扩展路由失败。 | 请联系技术支持。 |
| EndPoint.4019 |  | 删除扩展路由失败。 | 请联系技术支持。 |
| EndPoint.4020 |  | 查询路由L3-agent失败。 | 请联系技术支持。 |
| EndPoint.4025 |  | 规格已经被使用。 | 请联系技术支持。 |
| EndPoint.4026 |  | 查询VPC默认路由表失败。 | 请联系技术支持。 |
| EndPoint.4027 |  | 查询VPC路由表列表失败。 | 请联系技术支持。 |
| EndPoint.4028 |  | 添加路由到VPC路由表失败。 | 请联系技术支持。 |
| EndPoint.4029 |  | 从VPC路由表中删除路由失败。 | 请联系技术支持。 |
| EndPoint.4030 |  | 未找到路由表。 | 请联系技术支持。 |
| EndPoint.0003 |  | 鉴权失败或未提供有效鉴权信息。 | 确认是否开通权限。 |
| EndPoint.0004 |  | 鉴权信息错误或无相应权限。 | 确认是否开通权限。 |
| EndPoint.0005 |  | 请求的相关资源不存在。 | 确认输入的参数是否正确。 |
| EndPoint.2006 |  | 请求的终端节点不存在。 | 请输入正确的终端节点。 |
| EndPoint.2007 |  | 终端节点信息不存在。 | 请输入正确的终端节点，确认终端节点是否被删除。 |
| EndPoint.2008 |  | 终端节点已经被删除。 | 确认终端节点是否被删除。 |
| EndPoint.2030 |  | 查询markerId为空。 | 请输入有效的marker ID。 |
| EndPoint.4004 |  | 子网未找到 | 请核对输入的subnet_id，如若不行请联系技术支持。 |
| EndPoint.4008 |  | 获取不到network。 | 请联系技术支持。 |
| EndPoint.4012 |  | 端口未找到。 | 请联系技术支持。 |
| EndPoint.4021 |  | 路由L3-agen不存在。 | 请联系技术支持。 |
| EndPoint.0001 |  | 系统异常，请重试。 | 请重试，如若再次出现异常，请联系技术支持。 |
| EndPoint.0011 |  | 请求体为空。 | 请重新输入请求体。 |
| EndPoint.0012 |  | 请求体头为空。 | 请输入请求头。 |
| EndPoint.0013 |  | 请求超时。 | 重试失败请联系技术支持。 |
| EndPoint.2010 |  | 输入参数子网ID为空。 | Enter a valid subnet ID. |
| EndPoint.2041 |  | 端口IP地址无效。 | 请输入正确的端口IP。 |
| EndPoint.2042 |  | 端口IP正在使用。 | 请输入正确的端口IP。 |
| EndPoint.2043 |  | 端口IP对子网无效。 | 请输入正确的端口IP。 |
| EndPoint.2044 |  | 白名单无效。 | 请输入正确的参数。 |
| EndPoint.2045 |  | 已达到白名单记录的最大数量。 | 请联系技术支持。 |
| EndPoint.2046 |  | 无法修改指定的mac终端节点。 | 请联系技术支持。 |
| EndPoint.2047 |  | 状态为“失败”的VPC终端节点不能修改。 | 请选择有效的VPC终端节点。 |
| EndPoint.2048 |  | VPC终端节点策略无效。 | 请输入正确的参数。 |
| EndPoint.2049 |  | VPC终端节点没有已关联的策略。 | 请联系技术支持。 |
| EndPoint.2050 |  | 终端节点已被禁用。 | 请联系技术支持。 |
| EndPoint.2051 |  | 终端端点正在切换到新资源池。 | 请稍后重试。 |
| EndPoint.2052 |  | 终端节点无法回退。 | 请联系技术支持。 |
| EndPoint.1005 |  | DNS服务失败：创建DNS zone失败 | 请联系技术支持。 |
| EndPoint.6070 |  | 终端节点服务已经为高级模式。 | 终端节点服务已经为高级模式，不需要升级。 |

