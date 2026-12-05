package scaffold

import "fmt"

func genHooks(opts Options) (string, error) {
	n := opts.Names
	path := "/api/v1/" + n.PluralKebab
	paramPath := path + "/{" + n.ParamID + "}"
	paramKey := n.ParamID
	camel := n.CamelSingular
	content := fmt.Sprintf(`import { useQueryClient } from '@tanstack/react-query'
import { apiQueryClient } from '@/services/apiClient'

export interface %[1]sQueryHookOptions {
  enabled?: boolean
}

export function list%[2]sQueryOptions(pageSize?: number, pageToken?: string) {
  return apiQueryClient.queryOptions('get', '%[3]s', {
    params: {
      query: {
        pageSize,
        pageToken,
      },
    },
  })
}

export function %[5]sQueryOptions(%[5]sId: string) {
  return apiQueryClient.queryOptions('get', '%[4]s', {
    params: {
      path: {
        %[6]s: %[5]sId,
      },
    },
  })
}

export function use%[2]sQuery(pageSize?: number, pageToken?: string, options?: %[1]sQueryHookOptions) {
  return apiQueryClient.useQuery(
    'get',
    '%[3]s',
    {
      params: {
        query: {
          pageSize,
          pageToken,
        },
      },
    },
    options,
  )
}

export function use%[1]sQuery(%[5]sId: string, options?: %[1]sQueryHookOptions) {
  return apiQueryClient.useQuery(
    'get',
    '%[4]s',
    {
      params: {
        path: {
          %[6]s: %[5]sId,
        },
      },
    },
    options,
  )
}

export function useCreate%[1]sMutation() {
  const queryClient = useQueryClient()
  return apiQueryClient.useMutation('post', '%[3]s', {
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['get', '%[3]s'] })
    },
  })
}

export function useDelete%[1]sMutation() {
  const queryClient = useQueryClient()
  return apiQueryClient.useMutation('delete', '%[4]s', {
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['get', '%[3]s'] })
    },
  })
}
`,
		n.PascalSingular,
		n.PascalPlural,
		path,
		paramPath,
		camel,
		paramKey,
	)
	return content, nil
}
