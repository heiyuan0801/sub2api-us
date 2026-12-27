<script lang="ts">
import {
  cloneVNode,
  Comment,
  computed,
  defineComponent,
  h,
  isVNode,
  mergeProps,
  type HTMLAttributes,
  type PropType,
} from 'vue'
import UButton from '@nuxt/ui/components/Button.vue'
import { cn } from '@/lib/utils'
import { buttonVariants, type ButtonSize, type ButtonVariant } from '.'

export default defineComponent({
  name: 'UiButton',
  inheritAttrs: false,
  props: {
    variant: {
      type: String as PropType<ButtonVariant>,
      default: 'default',
    },
    size: {
      type: String as PropType<ButtonSize>,
      default: 'default',
    },
    type: {
      type: String as PropType<'button' | 'submit' | 'reset'>,
      default: undefined,
    },
    disabled: {
      type: Boolean,
      default: false,
    },
    loading: {
      type: Boolean,
      default: false,
    },
    as: {
      type: [String, Object] as PropType<string | Record<string, unknown>>,
      default: 'button',
    },
    asChild: {
      type: Boolean,
      default: false,
    },
    class: {
      type: [String, Array, Object] as PropType<HTMLAttributes['class']>,
      default: undefined,
    },
  },
  setup(props, { attrs, slots }) {
    const nuxtColor = computed<'primary' | 'error' | 'neutral'>(() => {
      switch (props.variant) {
        case 'destructive':
          return 'error'
        case 'outline':
        case 'secondary':
        case 'ghost':
          return 'neutral'
        default:
          return 'primary'
      }
    })

    const nuxtVariant = computed<'solid' | 'outline' | 'subtle' | 'ghost' | 'link'>(() => {
      switch (props.variant) {
        case 'outline':
          return 'outline'
        case 'secondary':
          return 'subtle'
        case 'ghost':
          return 'ghost'
        case 'link':
          return 'link'
        default:
          return 'solid'
      }
    })

    const nuxtSize = computed<'xs' | 'sm' | 'md' | 'lg'>(() => {
      if (props.size === 'icon-xs') return 'xs'
      if (props.size === 'sm' || props.size === 'icon-sm') return 'sm'
      if (props.size === 'lg' || props.size === 'icon-lg') return 'lg'
      return 'md'
    })

    const isIconSize = computed(
      () =>
        props.size === 'icon' ||
        props.size === 'icon-xs' ||
        props.size === 'icon-sm' ||
        props.size === 'icon-lg',
    )

    const sizeClass = computed(() => {
      switch (props.size) {
        case 'icon':
          return 'size-9 p-0'
        case 'icon-xs':
          return 'size-6 p-0 [&_svg:not([class*="size-"])]:size-3'
        case 'icon-sm':
          return 'size-8 p-0'
        case 'icon-lg':
          return 'size-10 p-0'
        case 'sm':
          return 'h-8 px-3 text-xs'
        case 'lg':
          return 'h-10 px-6 text-sm'
        default:
          return 'h-9 px-4 text-sm'
      }
    })

    return () => {
      const dataAttrs = {
        'data-slot': 'button',
        'data-variant': props.variant,
        'data-size': props.size,
      }

      const disabledAttrs = props.disabled
        ? { disabled: true, 'aria-disabled': 'true' }
        : {}

      if (props.asChild) {
        const children = slots.default?.() ?? []
        const target = children.find((node) => isVNode(node) && node.type !== Comment)
        if (target && isVNode(target)) {
          const merged = mergeProps(attrs, dataAttrs, disabledAttrs, {
            class: cn(buttonVariants({ variant: props.variant, size: props.size }), props.class),
          })
          return cloneVNode(target, merged, true)
        }
      }

      if (props.as !== 'button') {
        return h(
          props.as as any,
          mergeProps(attrs, dataAttrs, disabledAttrs, {
            class: cn(buttonVariants({ variant: props.variant, size: props.size }), props.class),
          }),
          slots.default?.(),
        )
      }

      const htmlType =
        props.type === 'submit' || props.type === 'reset' || props.type === 'button'
          ? props.type
          : 'button'

      return h(
        UButton,
        mergeProps(attrs, dataAttrs, {
          color: nuxtColor.value,
          variant: nuxtVariant.value,
          size: nuxtSize.value,
          square: isIconSize.value,
          type: htmlType,
          disabled: props.disabled,
          loading: props.loading,
          class: cn(
            'justify-center gap-2 rounded-lg font-medium shadow-none [&_svg]:pointer-events-none [&_svg]:shrink-0',
            props.variant === 'link' && 'underline-offset-4 hover:underline',
            sizeClass.value,
            props.class,
          ),
        }),
        slots,
      )
    }
  },
})
</script>
