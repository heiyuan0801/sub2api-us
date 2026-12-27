import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import { Badge, badgeVariants } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'

const wrappers: VueWrapper[] = []

afterEach(() => {
  wrappers.forEach((wrapper) => wrapper.unmount())
  wrappers.length = 0
  document.body.innerHTML = ''
})

describe('UI facade primitives on Nuxt UI v4', () => {
  describe('Button', () => {
    it('renders UButton with kedaya flat hairline classes, data attributes, and forwards click/type', async () => {
      const onClick = vi.fn()
      const wrapper = mount(Button, {
        props: { variant: 'outline', size: 'sm', type: 'submit' },
        attrs: { onClick, 'data-testid': 'save-btn' },
        slots: { default: 'Save' },
      })
      wrappers.push(wrapper)

      const button = wrapper.get('button')
      expect(button.text()).toBe('Save')
      expect(button.attributes('type')).toBe('submit')
      expect(button.attributes('data-slot')).toBe('button')
      expect(button.attributes('data-variant')).toBe('outline')
      expect(button.attributes('data-size')).toBe('sm')
      expect(button.attributes('data-testid')).toBe('save-btn')
      expect(button.classes()).toContain('shadow-none')
      expect(button.classes()).not.toContain('arco-btn')

      await button.trigger('click')
      expect(onClick).toHaveBeenCalledTimes(1)
    })

    it('blocks clicks when disabled or loading', async () => {
      const onClick = vi.fn()
      const wrapper = mount(Button, {
        props: { variant: 'destructive', disabled: true },
        attrs: { onClick },
        slots: { default: 'Delete' },
      })
      wrappers.push(wrapper)

      const button = wrapper.get('button')
      expect(button.attributes('disabled')).toBeDefined()
      await button.trigger('click')
      expect(onClick).not.toHaveBeenCalled()

      await wrapper.setProps({ disabled: false, loading: true })
      expect(button.attributes('disabled')).toBeDefined()
      await button.trigger('click')
      expect(onClick).not.toHaveBeenCalled()
    })

    it('preserves semantic elements via asChild and as props without Arco classes', () => {
      const linkWrapper = mount(Button, {
        props: { asChild: true, variant: 'outline', size: 'sm' },
        slots: { default: '<a href="/docs">Docs</a>' },
      })
      wrappers.push(linkWrapper)

      expect(linkWrapper.element.tagName).toBe('A')
      expect(linkWrapper.attributes('href')).toBe('/docs')
      expect(linkWrapper.attributes('data-slot')).toBe('button')
      expect(linkWrapper.classes()).not.toContain('arco-btn')
      expect(linkWrapper.find('button').exists()).toBe(false)

      const spanWrapper = mount(Button, {
        props: { as: 'span', variant: 'ghost', size: 'icon-xs' },
        slots: { default: 'X' },
      })
      wrappers.push(spanWrapper)
      expect(spanWrapper.element.tagName).toBe('SPAN')
      expect(spanWrapper.attributes('data-size')).toBe('icon-xs')

      const classes = buttonVariants({ variant: 'default', size: 'default' })
      expect(classes).toContain('bg-primary')
      expect(classes).toContain('shadow-none')
      expect(classes).not.toContain('arco-btn')
    })
  })

  describe('Badge', () => {
    it('renders UBadge across all legacy variants with tabular hairline tokens', () => {
      for (const variant of ['default', 'secondary', 'destructive', 'outline'] as const) {
        const wrapper = mount(Badge, {
          props: { variant },
          slots: { default: variant },
        })
        wrappers.push(wrapper)

        expect(wrapper.text()).toBe(variant)
        expect(wrapper.attributes('data-slot')).toBe('badge')
        expect(wrapper.classes()).toContain('tabular-nums')
        expect(wrapper.classes()).toContain('shadow-none')
      }

      const helperClasses = badgeVariants({ variant: 'destructive' })
      expect(helperClasses).toContain('text-error')
      expect(helperClasses).toContain('shadow-none')
    })
  })

  describe('Card', () => {
    it('renders UCard with subcomponents and zero Arco wrapper classes', () => {
      const Host = defineComponent({
        components: {
          Card,
          CardHeader,
          CardTitle,
          CardDescription,
          CardAction,
          CardContent,
          CardFooter,
        },
        template: `
          <Card class="custom-card">
            <CardHeader>
              <CardTitle>Title</CardTitle>
              <CardDescription>Description</CardDescription>
              <CardAction><span>Act</span></CardAction>
            </CardHeader>
            <CardContent>Body</CardContent>
            <CardFooter>Footer</CardFooter>
          </Card>
        `,
      })

      const wrapper = mount(Host)
      wrappers.push(wrapper)

      const card = wrapper.get('[data-slot="card"]')
      expect(card.classes()).toContain('custom-card')
      expect(card.classes()).toContain('shadow-none')
      expect(card.classes()).not.toContain('arco-ui-card')
      expect(wrapper.get('[data-slot="card-title"]').text()).toBe('Title')
      expect(wrapper.get('[data-slot="card-description"]').text()).toBe('Description')
      expect(wrapper.get('[data-slot="card-action"]').text()).toBe('Act')
      expect(wrapper.get('[data-slot="card-content"]').text()).toBe('Body')
      expect(wrapper.get('[data-slot="card-footer"]').text()).toBe('Footer')
    })
  })

  describe('Input', () => {
    it('forwards modelValue, native input attributes, error state, and strips legacy .input class', async () => {
      const wrapper = mount(Input, {
        props: {
          modelValue: '',
          placeholder: 'Email',
          readonly: true,
          class: 'input pr-11 input-error max-w-sm',
        },
        attrs: {
          id: 'email-field',
          type: 'email',
          required: true,
          autocomplete: 'email',
          'data-testid': 'email-input',
        },
      })
      wrappers.push(wrapper)

      expect(wrapper.attributes('data-slot')).toBe('input')
      expect(wrapper.classes()).toContain('max-w-sm')
      expect(wrapper.classes()).not.toContain('input')
      expect(wrapper.classes()).not.toContain('input-error')

      const input = wrapper.get('input')
      expect(input.attributes('id')).toBe('email-field')
      expect(input.attributes('type')).toBe('email')
      expect(input.attributes('autocomplete')).toBe('email')
      expect(input.attributes('placeholder')).toBe('Email')
      expect(input.attributes('required')).toBeDefined()
      expect(input.attributes('readonly')).toBeDefined()
      expect(input.attributes('data-testid')).toBe('email-input')
      expect(input.classes()).toContain('pr-11')
      expect(input.classes()).toContain('ring-error')
      expect(input.classes()).not.toContain('input')
      expect(input.attributes('aria-invalid')).toBe('true')

      await wrapper.setProps({ class: 'input pr-11 max-w-sm' })
      expect(input.attributes('aria-invalid')).toBeUndefined()

      await input.setValue('hello@example.test')
      expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['hello@example.test'])
    })
  })

  describe('Switch', () => {
    it('renders USwitch with role="switch", disabled gating, and update:modelValue', async () => {
      const wrapper = mount(Switch, {
        props: { modelValue: false, disabled: true },
        attrs: { 'aria-label': 'Auto renew', 'data-test': 'renew-switch' },
      })
      wrappers.push(wrapper)

      expect(wrapper.attributes('data-slot')).toBe('switch')
      const control = wrapper.get('[role="switch"]')
      expect(control.attributes('aria-label')).toBe('Auto renew')
      expect(control.attributes('data-test')).toBe('renew-switch')

      await control.trigger('click')
      expect(wrapper.emitted('update:modelValue')).toBeUndefined()

      await wrapper.setProps({ disabled: false })
      await control.trigger('click')
      expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([true])
    })
  })

  describe('Skeleton', () => {
    it('renders USkeleton with presentation role so it never collides with [role="alert"]', () => {
      const wrapper = mount(Skeleton, {
        props: { class: 'h-6 w-32' },
      })
      wrappers.push(wrapper)

      expect(wrapper.attributes('data-slot')).toBe('skeleton')
      expect(wrapper.attributes('role')).toBe('presentation')
      expect(wrapper.attributes('aria-hidden')).toBe('true')
      expect(wrapper.find('[role="alert"]').exists()).toBe(false)
      expect(wrapper.classes()).toContain('h-6')
      expect(wrapper.classes()).toContain('w-32')
      expect(wrapper.classes()).not.toContain('arco-skeleton-line-row')
    })
  })

  describe('Tabs', () => {
    it('switches tabs via v-model and supports keyboard navigation', async () => {
      const Host = defineComponent({
        components: { Tabs, TabsList, TabsTrigger, TabsContent },
        setup() {
          const active = ref<'a' | 'b'>('a')
          return { active }
        },
        template: `
          <Tabs v-model="active">
            <TabsList aria-label="Demo tabs">
              <TabsTrigger value="a">Tab A</TabsTrigger>
              <TabsTrigger value="b">Tab B</TabsTrigger>
            </TabsList>
            <TabsContent value="a">Panel A</TabsContent>
            <TabsContent value="b">Panel B</TabsContent>
          </Tabs>
        `,
      })

      const wrapper = mount(Host, { attachTo: document.body })
      wrappers.push(wrapper)

      const list = wrapper.get('[data-slot="tabs-list"]')
      expect(list.classes()).not.toContain('arco-tabs-nav-tab')
      expect(wrapper.get('[data-slot="tabs-content"]').text()).toBe('Panel A')

      const triggers = wrapper.findAll('[role="tab"]')
      expect(triggers[0]!.attributes('data-state')).toBe('active')
      expect(triggers[1]!.attributes('data-state')).toBe('inactive')

      ;(triggers[0]!.element as HTMLButtonElement).focus()
      await list.trigger('keydown', { key: 'ArrowRight' })

      expect(triggers[1]!.attributes('data-state')).toBe('active')
      expect(wrapper.get('[data-slot="tabs-content"]').text()).toBe('Panel B')
    })
  })
})
